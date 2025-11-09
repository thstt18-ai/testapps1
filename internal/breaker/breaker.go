package breaker

import (
        "sync"
        "time"
)

type State int

const (
        StateClosed State = iota
        StateOpen
        StateHalfOpen
)

type CircuitBreaker struct {
        mu              sync.RWMutex
        state           State
        failures        int64
        successes       int64
        threshold       float64
        timeout         time.Duration
        nextAttempt     time.Time
        totalRequests   int64
}

func New(threshold float64, timeout time.Duration) *CircuitBreaker {
        return &CircuitBreaker{
                state:     StateClosed,
                threshold: threshold,
                timeout:   timeout,
        }
}

func (cb *CircuitBreaker) Call(fn func() error) error {
        if !cb.CanExecute() {
                return ErrCircuitOpen
        }

        err := fn()
        
        cb.RecordResult(err == nil)
        
        return err
}

func (cb *CircuitBreaker) CanExecute() bool {
        cb.mu.Lock()
        defer cb.mu.Unlock()

        if cb.state == StateOpen {
                if time.Now().After(cb.nextAttempt) {
                        cb.state = StateHalfOpen
                        return true
                }
                return false
        }
        
        return true
}

func (cb *CircuitBreaker) RecordResult(success bool) {
        cb.mu.Lock()
        defer cb.mu.Unlock()

        cb.totalRequests++
        
        if success {
                cb.successes++
                if cb.state == StateHalfOpen {
                        cb.state = StateClosed
                        cb.failures = 0
                        cb.successes = 0
                        cb.totalRequests = 0
                }
        } else {
                cb.failures++
        }

        if cb.totalRequests >= 10 {
                errorRate := float64(cb.failures) / float64(cb.totalRequests)
                if errorRate >= cb.threshold {
                        cb.state = StateOpen
                        cb.nextAttempt = time.Now().Add(cb.timeout)
                        cb.failures = 0
                        cb.successes = 0
                        cb.totalRequests = 0
                }
        }
}

func (cb *CircuitBreaker) GetState() State {
        cb.mu.RLock()
        defer cb.mu.RUnlock()
        return cb.state
}

var ErrCircuitOpen = &CircuitOpenError{}

type CircuitOpenError struct{}

func (e *CircuitOpenError) Error() string {
        return "circuit breaker is open"
}
