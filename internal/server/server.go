package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"

	"rapidgate/internal/breaker"
	"rapidgate/internal/config"
	"rapidgate/internal/limiter"
	"rapidgate/internal/metrics"
	"rapidgate/internal/proxy"
	"rapidgate/internal/web"
)

type Server struct {
	config       *config.Config
	logger       zerolog.Logger
	metrics      *metrics.Metrics
	proxy        *proxy.Proxy
	limiter      *limiter.TokenBucket
	ipLimiter    *limiter.IPRateLimiter
	breaker      *breaker.CircuitBreaker
	convertProxy *proxy.ConvertAPIProxy
	server       *fasthttp.Server
	ui           *web.UI
}

func New(cfg *config.Config, logger zerolog.Logger) *Server {
	m := metrics.New()

	srv := &Server{
		config:       cfg,
		logger:       logger,
		metrics:      m,
		proxy:        proxy.New(cfg.UpstreamURL, cfg.MaxIdleConns, cfg.RapidAPIHost, cfg.RapidAPIKey),
		limiter:      limiter.NewTokenBucket(int64(cfg.RateLimitRPS), int64(cfg.RateLimitRPS)),
		ipLimiter:    limiter.NewIPRateLimiter(1000, 1000), // 1000 requests/hour per IP
		breaker:      breaker.New(cfg.CircuitBreakerThreshold, cfg.CircuitBreakerTimeout),
		convertProxy: proxy.NewConvertAPIProxy(cfg, m, logger),
	}

	srv.ui = web.NewUI(cfg, m)

	return srv
}

func (s *Server) Start() error {
	s.server = &fasthttp.Server{
		Handler:            s.handler,
		Name:               "rapidgate",
		Concurrency:        100000,
		ReadTimeout:        30 * time.Second,
		WriteTimeout:       30 * time.Second,
		MaxRequestBodySize: 10 * 1024 * 1024,
		DisableKeepalive:   false,
	}

	go s.startMetricsServer()

	s.logger.Info().
		Str("port", s.config.Port).
		Str("upstream", s.config.UpstreamURL).
		Msg("Starting rapidgate server")

	errChan := make(chan error, 1)
	go func() {
		if err := s.server.ListenAndServe("0.0.0.0:" + s.config.Port); err != nil {
			errChan <- err
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	case sig := <-sigChan:
		s.logger.Info().Str("signal", sig.String()).Msg("Shutting down gracefully")
		return s.Shutdown()
	}
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	errChan := make(chan error, 1)
	go func() {
		errChan <- s.server.Shutdown()
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) handler(ctx *fasthttp.RequestCtx) {
	path := string(ctx.Path())
	method := string(ctx.Method())

	// Health checks
	if path == "/ready" || path == "/live" {
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetBodyString(`{"status":"ok"}`)
		return
	}

	// UI routes
	if path == "/" || path == "/dashboard" {
		s.ui.HandleDashboard(ctx)
		return
	}

	// API endpoints - must be before auth check
	if path == "/api/stats" && method == "GET" {
		s.ui.HandleStats(ctx)
		return
	}
	if path == "/api/secret" && method == "POST" {
		s.ui.HandleUpdateSecret(ctx)
		return
	}
	if path == "/api/config" && method == "POST" {
		s.ui.HandleUpdateConfig(ctx)
		return
	}

	// ConvertAPI endpoint
	if path == "/v1/convert" && method == "POST" {
		// IP-based rate limiting
		clientIP := ctx.RemoteIP().String()
		ipLimiter := s.ipLimiter.GetLimiter(clientIP)

		if !ipLimiter.Allow() {
			ctx.Response.Header.Set("X-RateLimit-Limit", "1000")
			ctx.Response.Header.Set("X-RateLimit-Remaining", "0")
			ctx.Response.Header.Set("X-RateLimit-Reset", "3600")
			ctx.Response.Header.Set("Retry-After", "60")
			ctx.Error("Rate limit exceeded for your IP", fasthttp.StatusTooManyRequests)
			s.metrics.RateLimitHits.Inc()
			return
		}

		// Global rate limiting
		if !s.limiter.Allow() {
			ctx.Response.Header.Set("Retry-After", "60")
			ctx.Error("Service temporarily unavailable", fasthttp.StatusServiceUnavailable)
			s.metrics.RateLimitHits.Inc()
			return
		}

		s.convertProxy.HandleConvert(ctx)
		return
	}

	// Authentication for proxied requests
	if !s.checkAuth(ctx) {
		ctx.Error("Unauthorized", fasthttp.StatusUnauthorized)
		s.metrics.ErrorsTotal.Inc()
		return
	}

	// Rate limiting for other requests
	if !s.limiter.Allow() {
		ctx.Error("Rate limit exceeded", fasthttp.StatusTooManyRequests)
		s.metrics.RateLimitHits.Inc()
		return
	}

	s.metrics.RequestsTotal.Inc()
	s.metrics.IncInFlight()
	defer s.metrics.DecInFlight()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		s.metrics.RequestDuration.Observe(duration)
	}()

	err := s.breaker.Call(func() error {
		return s.proxy.ProxyWithRetry(
			ctx,
			s.config.RetryAttempts,
			s.config.RetryMinDelay,
			s.config.RetryMaxDelay,
		)
	})

	if err != nil {
		s.logger.Error().Err(err).Msg("Proxy error")

		if err == breaker.ErrCircuitOpen {
			ctx.Error("Service temporarily unavailable", fasthttp.StatusServiceUnavailable)
			s.metrics.CircuitBreakerTrips.Inc()
		} else {
			ctx.Error("Bad gateway", fasthttp.StatusBadGateway)
		}

		s.metrics.ErrorsTotal.Inc()
		return
	}

	s.logger.Debug().
		Str("path", path).
		Int("status", ctx.Response.StatusCode()).
		Float64("duration_ms", time.Since(start).Seconds()*1000).
		Msg("Request processed")
}

func (s *Server) checkAuth(ctx *fasthttp.RequestCtx) bool {
	secret := string(ctx.Request.Header.Peek("X-RapidAPI-Proxy-Secret"))
	return secret == s.ui.GetSecret()
}

func (s *Server) startMetricsServer() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	metricsServer := &fasthttp.Server{
		Handler: fasthttpadaptor.NewFastHTTPHandler(mux),
		Name:    "rapidgate-metrics",
	}

	s.logger.Info().Str("port", s.config.MetricsPort).Msg("Starting metrics server")

	if err := metricsServer.ListenAndServe("0.0.0.0:" + s.config.MetricsPort); err != nil {
		s.logger.Error().Err(err).Msg("Metrics server error")
	}
}