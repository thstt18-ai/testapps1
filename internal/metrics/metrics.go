package metrics

import (
	"sync/atomic"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	dto "github.com/prometheus/client_model/go"
)

type Metrics struct {
	RequestsTotal       prometheus.Counter
	RequestDuration     prometheus.Histogram
	RequestsInFlight    *atomic.Int64
	ErrorsTotal         prometheus.Counter
	RateLimitHits       prometheus.Counter
	CircuitBreakerTrips prometheus.Counter
}

func New() *Metrics {
	return &Metrics{
		RequestsTotal: promauto.NewCounter(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		}),
		RequestDuration: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		}),
		RequestsInFlight: &atomic.Int64{},
		ErrorsTotal: promauto.NewCounter(prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP errors",
		}),
		RateLimitHits: promauto.NewCounter(prometheus.CounterOpts{
			Name: "rate_limit_hits_total",
			Help: "Total number of rate limit hits",
		}),
		CircuitBreakerTrips: promauto.NewCounter(prometheus.CounterOpts{
			Name: "circuit_breaker_trips_total",
			Help: "Total number of circuit breaker trips",
		}),
	}
}

func (m *Metrics) IncInFlight() {
	m.RequestsInFlight.Add(1)
}

func (m *Metrics) DecInFlight() {
	m.RequestsInFlight.Add(-1)
}

func (m *Metrics) GetInFlight() int64 {
	return m.RequestsInFlight.Load()
}

func (m *Metrics) GetRequestsTotal() float64 {
	return getCounterValue(m.RequestsTotal)
}

func (m *Metrics) GetErrorsTotal() float64 {
	return getCounterValue(m.ErrorsTotal)
}

func (m *Metrics) GetRateLimitHits() float64 {
	return getCounterValue(m.RateLimitHits)
}

func (m *Metrics) GetCircuitBreakerTrips() float64 {
	return getCounterValue(m.CircuitBreakerTrips)
}

func getCounterValue(counter prometheus.Counter) float64 {
	var metric dto.Metric
	if err := counter.Write(&metric); err != nil {
		return 0
	}
	if metric.Counter == nil {
		return 0
	}
	return metric.Counter.GetValue()
}