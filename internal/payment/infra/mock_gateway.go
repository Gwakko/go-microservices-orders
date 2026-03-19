package infra

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"
	"github.com/gwakko/go-microservices-orders/internal/payment/domain"
)

// MockGateway simulates an external payment provider with configurable failure rate.
type MockGateway struct {
	failureRate int // percentage 0-100
}

// NewMockGateway creates a MockGateway with the given failure rate (0-100).
func NewMockGateway(failureRate int) *MockGateway {
	if failureRate < 0 {
		failureRate = 0
	}
	if failureRate > 100 {
		failureRate = 100
	}
	return &MockGateway{failureRate: failureRate}
}

func (g *MockGateway) Charge(ctx context.Context, req domain.ChargeRequest) (*domain.ChargeResult, error) {
	// Simulate latency: 100-500ms
	latency := time.Duration(100+rand.IntN(400)) * time.Millisecond
	select {
	case <-time.After(latency):
	case <-ctx.Done():
		return nil, fmt.Errorf("mock_gateway.Charge: %w", ctx.Err())
	}

	// Simulate failure based on configured rate
	if rand.IntN(100) < g.failureRate {
		return &domain.ChargeResult{
			Success: false,
			Error:   "payment declined by gateway",
		}, nil
	}

	return &domain.ChargeResult{
		GatewayRef: fmt.Sprintf("gw_%s", uuid.NewString()),
		Success:    true,
	}, nil
}
