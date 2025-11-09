
package proxy

import (
	"fmt"
	"io"
	"time"

	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp"
	"rapidgate/internal/config"
	"rapidgate/internal/metrics"
)

const (
	convertAPIURL     = "https://v2.convertapi.com/convert/pdf/to/xlsx"
	convertAPITimeout = 30 * time.Second
	maxRetries        = 2
)

type ConvertAPIProxy struct {
	cfg     *config.Config
	client  *fasthttp.HostClient
	metrics *metrics.Metrics
	logger  zerolog.Logger
}

func NewConvertAPIProxy(cfg *config.Config, m *metrics.Metrics, l zerolog.Logger) *ConvertAPIProxy {
	client := &fasthttp.HostClient{
		Addr:                "v2.convertapi.com:443",
		IsTLS:               true,
		MaxConns:            1000,
		MaxIdleConnDuration: 60 * time.Second,
		ReadTimeout:         convertAPITimeout,
		WriteTimeout:        convertAPITimeout,
		MaxResponseBodySize: 50 * 1024 * 1024, // 50 MB max response
	}

	return &ConvertAPIProxy{
		cfg:     cfg,
		client:  client,
		metrics: m,
		logger:  l,
	}
}

func (p *ConvertAPIProxy) HandleConvert(ctx *fasthttp.RequestCtx) {
	start := time.Now()

	// Verify secret
	secret := string(ctx.Request.Header.Peek("X-RapidAPI-Proxy-Secret"))
	if secret != p.cfg.RapidSecret {
		ctx.Error("Unauthorized", fasthttp.StatusUnauthorized)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Check body size
	if ctx.Request.Header.ContentLength() > int(p.cfg.MaxBodySize) {
		ctx.Error("Request body too large", fasthttp.StatusRequestEntityTooLarge)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Parse multipart form
	mf, err := ctx.MultipartForm()
	if err != nil {
		p.logger.Error().Err(err).Msg("Failed to parse multipart form")
		ctx.Error("Invalid multipart form", fasthttp.StatusBadRequest)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Get file from form
	files, ok := mf.File["file"]
	if !ok || len(files) == 0 {
		ctx.Error("No file uploaded", fasthttp.StatusBadRequest)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	file := files[0]
	if file.Size > p.cfg.MaxBodySize {
		ctx.Error("File too large", fasthttp.StatusRequestEntityTooLarge)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Open uploaded file
	f, err := file.Open()
	if err != nil {
		p.logger.Error().Err(err).Msg("Failed to open uploaded file")
		ctx.Error("Internal server error", fasthttp.StatusInternalServerError)
		p.metrics.ErrorsTotal.Inc()
		return
	}
	defer f.Close()

	// Read file content (streaming would be better but ConvertAPI needs full body)
	fileData, err := io.ReadAll(f)
	if err != nil {
		p.logger.Error().Err(err).Msg("Failed to read file")
		ctx.Error("Internal server error", fasthttp.StatusInternalServerError)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Prepare request to ConvertAPI
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(convertAPIURL)
	req.Header.SetMethod("POST")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.cfg.ConvertAPIToken))

	// Create multipart writer
	boundary := "----RapidGateBoundary"
	req.Header.SetContentType("multipart/form-data; boundary=" + boundary)

	// Build multipart body
	body := []byte{}
	body = append(body, []byte("--"+boundary+"\r\n")...)
	body = append(body, []byte(fmt.Sprintf("Content-Disposition: form-data; name=\"File\"; filename=\"%s\"\r\n", file.Filename))...)
	body = append(body, []byte("Content-Type: application/pdf\r\n\r\n")...)
	body = append(body, fileData...)
	body = append(body, []byte("\r\n--"+boundary+"--\r\n")...)

	req.SetBody(body)

	// Execute request with retries
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(20*(1<<uint(attempt-1))) * time.Millisecond
			if backoff > 200*time.Millisecond {
				backoff = 200 * time.Millisecond
			}
			time.Sleep(backoff)
		}

		err = p.client.DoTimeout(req, resp, convertAPITimeout)
		if err == nil {
			break
		}
		lastErr = err
		p.logger.Warn().Err(err).Int("attempt", attempt+1).Msg("ConvertAPI request failed")
	}

	if lastErr != nil {
		p.logger.Error().Err(lastErr).Msg("ConvertAPI request failed after retries")
		ctx.Error("Service unavailable", fasthttp.StatusServiceUnavailable)
		p.metrics.ErrorsTotal.Inc()
		return
	}

	// Record metrics
	duration := time.Since(start).Seconds()
	p.metrics.RequestDuration.Observe(duration)
	p.metrics.RequestsTotal.Inc()

	// Log request
	p.logger.Info().
		Int("status", resp.StatusCode()).
		Float64("duration", duration).
		Int64("bytes", int64(len(fileData))).
		Str("filename", file.Filename).
		Msg("ConvertAPI request completed")

	// Handle non-200 responses
	if resp.StatusCode() != fasthttp.StatusOK {
		ctx.SetStatusCode(resp.StatusCode())
		ctx.SetContentType("application/json")
		ctx.SetBody(resp.Body())
		return
	}

	// Return XLSX file
	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetContentType("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	ctx.Response.Header.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.xlsx\"", file.Filename[:len(file.Filename)-4]))
	ctx.SetBody(resp.Body())
}
