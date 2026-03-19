package infra

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gwakko/go-microservices-orders/internal/payment/domain"
	"github.com/gwakko/go-microservices-orders/pkg/errors"
)

// BreakerState represents the state of the circuit breaker.
type BreakerState int

const (
	StateClosed   BreakerState = iota // normal operation
	StateOpen                         // rejecting requests
	StateHalfOpen                     // testing recovery
)

func (s BreakerState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// Breaker implements a circuit breaker state machine.
type Breaker struct {
	mu              sync.Mutex
	state           BreakerState
	failureCount    int
	successCount    int
	maxFailures     int
	successThreshold int
	timeout         time.Duration
	openedAt        time.Time
}

// NewBreaker creates a new Breaker with the given thresholds.
func NewBreaker(maxFailures, successThreshold int, timeout time.Duration) *Breaker {
	return &Breaker{
		state:            StateClosed,
		maxFailures:      maxFailures,
		successThreshold: successThreshold,
		timeout:          timeout,
	}
}

// Allow checks whether a request is allowed through the breaker.
func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch b.state {
	case StateClosed:
		return true
	case StateOpen:
		if time.Since(b.openedAt) >= b.timeout {
			b.state = StateHalfOpen
			b.successCount = 0
			return true
		}
		return false
	case StateHalfOpen:
		return true
	default:
		return false
	}
}

// RecordSuccess records a successful request.
func (b *Breaker) RecordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch b.state {
	case StateClosed:
		b.failureCount = 0
	case StateHalfOpen:
		b.successCount++
		if b.successCount >= b.successThreshold {
			b.state = StateClosed
			b.failureCount = 0
			b.successCount = 0
		}
	}
}

// RecordFailure records a failed request.
func (b *Breaker) RecordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch b.state {
	case StateClosed:
		b.failureCount++
		if b.failureCount >= b.maxFailures {
			b.state = StateOpen
			b.openedAt = time.Now()
		}
	case StateHalfOpen:
		b.state = StateOpen
		b.openedAt = time.Now()
		b.successCount = 0
	}
}

// CircuitBreakerGateway wraps a PaymentGateway with circuit breaker protection.
type CircuitBreakerGateway struct {
	gateway domain.PaymentGateway
	breaker *Breaker
}

// NewCircuitBreakerGateway creates a new CircuitBreakerGateway.
// Default settings: 5 failures to open, 30s timeout, 2 successes to close.
func NewCircuitBreakerGateway(gateway domain.PaymentGateway) *CircuitBreakerGateway {
	return &CircuitBreakerGateway{
		gateway: gateway,
		breaker: NewBreaker(5, 2, 30*time.Second),
	}
}

func (cb *CircuitBreakerGateway) Charge(ctx context.Context, req domain.ChargeRequest) (*domain.ChargeResult, error) {
	if !cb.breaker.Allow() {
		return nil, fmt.Errorf("circuit_breaker.Charge: %w", errors.ErrUnavailable)
	}

	result, err := cb.gateway.Charge(ctx, req)
	if err != nil {
		cb.breaker.RecordFailure()
		return nil, fmt.Errorf("circuit_breaker.Charge: %w", err)
	}

	if !result.Success {
		cb.breaker.RecordFailure()
	} else {
		cb.breaker.RecordSuccess()
	}

	return result, nil
}
