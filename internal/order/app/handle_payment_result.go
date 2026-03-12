package app

import (
	"context"
	"fmt"

	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// Payment event type constants.
const (
	EventPaymentCompleted = "payment.completed"
	EventPaymentFailed    = "payment.failed"
)

// PaymentResult holds the data from a payment event.
type PaymentResult struct {
	OrderID types.OrderID
	Success bool
	Reason  string
}

// HandlePaymentResultUseCase processes payment completion and failure events.
type HandlePaymentResultUseCase struct {
	repo      domain.OrderRepository
	publisher events.Publisher
}

// NewHandlePaymentResultUseCase creates a new HandlePaymentResultUseCase.
func NewHandlePaymentResultUseCase(repo domain.OrderRepository, publisher events.Publisher) *HandlePaymentResultUseCase {
	return &HandlePaymentResultUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

// Execute processes a payment result and updates the order accordingly.
func (uc *HandlePaymentResultUseCase) Execute(ctx context.Context, result PaymentResult) error {
	order, err := uc.repo.FindByID(ctx, result.OrderID)
	if err != nil {
		return fmt.Errorf("handle payment result: find order: %w", err)
	}

	if result.Success {
		return uc.handleCompleted(ctx, order)
	}
	return uc.handleFailed(ctx, order, result.Reason)
}

func (uc *HandlePaymentResultUseCase) handleCompleted(ctx context.Context, order *domain.Order) error {
	if err := order.MarkPaid(); err != nil {
		return fmt.Errorf("handle payment result: %w", err)
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("handle payment result: update: %w", err)
	}

	evt, err := events.NewEnvelope(domain.EventOrderPaid, "order-service", 1, domain.OrderPaidEvent{
		OrderID: order.ID,
		UserID:  order.UserID,
	})
	if err != nil {
		return fmt.Errorf("handle payment result: build event: %w", err)
	}

	if err := uc.publisher.Publish(ctx, domain.EventOrderPaid, evt); err != nil {
		return fmt.Errorf("handle payment result: publish event: %w", err)
	}

	return nil
}

func (uc *HandlePaymentResultUseCase) handleFailed(ctx context.Context, order *domain.Order, reason string) error {
	if err := order.MarkFailed(); err != nil {
		return fmt.Errorf("handle payment result: %w", err)
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("handle payment result: update: %w", err)
	}

	evt, err := events.NewEnvelope(domain.EventOrderFailed, "order-service", 1, domain.OrderFailedEvent{
		OrderID: order.ID,
		Reason:  reason,
	})
	if err != nil {
		return fmt.Errorf("handle payment result: build event: %w", err)
	}

	if err := uc.publisher.Publish(ctx, domain.EventOrderFailed, evt); err != nil {
		return fmt.Errorf("handle payment result: publish event: %w", err)
	}

	return nil
}
