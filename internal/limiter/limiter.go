package limiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	capacity  int64
	tokens    int64
	rate      int64
	lastCheck time.Time
	mu        sync.Mutex
}

// IPRateLimiter manages per-IP rate limiting
type IPRateLimiter struct {
	limiters map[string]*TokenBucket
	mu       sync.RWMutex
	capacity int64
	rate     int64
}

func NewIPRateLimiter(capacity, rate int64) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*TokenBucket),
		capacity: capacity,
		rate:     rate,
	}
}

func (ipl *IPRateLimiter) GetLimiter(ip string) *TokenBucket {
	ipl.mu.RLock()
	limiter, exists := ipl.limiters[ip]
	ipl.mu.RUnlock()

	if exists {
		return limiter
	}

	ipl.mu.Lock()
	defer ipl.mu.Unlock()

	limiter = NewTokenBucket(ipl.capacity, ipl.rate)
	ipl.limiters[ip] = limiter
	return limiter
}

// Cleanup removes idle limiters (call periodically)
func (ipl *IPRateLimiter) Cleanup() {
	ipl.mu.Lock()
	defer ipl.mu.Unlock()

	for ip, limiter := range ipl.limiters {
		if time.Since(limiter.lastCheck) > time.Hour {
			delete(ipl.limiters, ip)
		}
	}
}

func NewTokenBucket(capacity, rate int64) *TokenBucket {
	return &TokenBucket{
		capacity:  capacity,
		tokens:    capacity,
		rate:      rate,
		lastCheck: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastCheck).Seconds()
	
	tb.tokens += int64(elapsed * float64(tb.rate))
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	
	tb.lastCheck = now
	
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	
	return false
}
