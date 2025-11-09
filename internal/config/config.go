package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	RapidSecret         string
	UpstreamURL         string
	RapidAPIHost        string
	RapidAPIKey         string
	ConvertAPIToken     string
	MaxBodySize         int64
	Port                string
	MetricsPort         string
	MaxIdleConns        int
	CacheSizeMB         int
	LogLevel            string
	GoMemLimit          string
	GoMaxProcs          string

	RateLimitRPS        int
	RetryAttempts       int
	RetryMinDelay       time.Duration
	RetryMaxDelay       time.Duration

	CircuitBreakerThreshold float64
	CircuitBreakerTimeout   time.Duration

	CostPerCall    int64 // in cents
	MaxDailyCost   int64 // in cents
	AlertThreshold int64 // number of free calls
}

func Load() *Config {
	return &Config{
		RapidSecret:         getEnv("RAPID_SECRET", "qwerty123"),
		UpstreamURL:         getEnv("UPSTREAM_URL", "https://httpbin.org"),
		RapidAPIHost:        getEnv("RAPIDAPI_HOST", ""),
		RapidAPIKey:         getEnv("RAPIDAPI_KEY", ""),
		ConvertAPIToken:     getEnv("CONVERTAPI_TOKEN", ""),
		MaxBodySize:         getEnvInt64("MAX_BODY_SIZE", 10485760), // 10 MB
		Port:                getEnv("PORT", "8080"),
		MetricsPort:         getEnv("METRICS_PORT", "9090"),
		MaxIdleConns:        getEnvAsInt("MAX_IDLE_CONNS", 2000),
		CacheSizeMB:         getEnvAsInt("CACHE_SIZE_MB", 64),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		GoMemLimit:          getEnv("GOMEMLIMIT", "300MiB"),
		GoMaxProcs:          getEnv("GOMAXPROCS", "0"),

		RateLimitRPS:   getEnvAsInt("RATE_LIMIT_RPS", 1000000),
		RetryAttempts:  getEnvAsInt("RETRY_ATTEMPTS", 2),
		RetryMinDelay:  time.Duration(getEnvAsInt("RETRY_MIN_DELAY_MS", 20)) * time.Millisecond,
		RetryMaxDelay:  time.Duration(getEnvAsInt("RETRY_MAX_DELAY_MS", 200)) * time.Millisecond,

		CircuitBreakerThreshold: getEnvAsFloat("CIRCUIT_BREAKER_THRESHOLD", 0.5),
		CircuitBreakerTimeout:   time.Duration(getEnvAsInt("CIRCUIT_BREAKER_TIMEOUT_S", 10)) * time.Second,

		CostPerCall:    int64(getEnvAsInt("COST_PER_CALL_CENTS", 80)), // $0.008
		MaxDailyCost:   int64(getEnvAsInt("MAX_DAILY_COST_CENTS", 2000)), // $20
		AlertThreshold: int64(getEnvAsInt("ALERT_THRESHOLD_CALLS", 10000)),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultVal int64) int64 {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.ParseInt(val, 10, 64); err == nil {
			return intVal
		}
	}
	return defaultVal
}