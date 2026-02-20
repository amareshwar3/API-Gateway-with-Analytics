package resilience

import (
	"errors"
	"sync"
	"time"
)

type State string

const (
	Closed   State = "CLOSED"
	Open     State = "OPEN"
	HalfOpen State = "HALF_OPEN"
)

type CircuitBreaker struct {
	mu              sync.Mutex
	state           State
	failureCount    int
	failureLimit    int
	resetTimeout    time.Duration
	lastFailureTime time.Time
}

func NewCircuitBreaker(limit int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:        Closed,
		failureLimit: limit,
		resetTimeout: timeout,
	}
}

func (cb *CircuitBreaker) Call(fn func() error) error {

	cb.mu.Lock()
	defer cb.mu.Unlock()

	// If OPEN, check if timeout passed
	if cb.state == Open {
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.state = HalfOpen
		} else {
			return errors.New("circuit breaker is OPEN")
		}
	}

	err := fn()

	if err != nil {
		cb.failureCount++
		cb.lastFailureTime = time.Now()

		if cb.failureCount >= cb.failureLimit {
			cb.state = Open
		}

		return err
	}

	// Success
	cb.failureCount = 0
	cb.state = Closed
	return nil
}

func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}
