package app

import (
	"context"
	"fmt"

	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// ConfirmOrderUseCase handles order confirmation.
type ConfirmOrderUseCase struct {
	repo      domain.OrderRepository
	publisher events.Publisher
}

// NewConfirmOrderUseCase creates a new ConfirmOrderUseCase.
func NewConfirmOrderUseCase(repo domain.OrderRepository, publisher events.Publisher) *ConfirmOrderUseCase {
	return &ConfirmOrderUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

// Execute confirms an order by its ID.
func (uc *ConfirmOrderUseCase) Execute(ctx context.Context, orderID types.OrderID) error {
	order, err := uc.repo.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("confirm order: find: %w", err)
	}

	if err := order.Confirm(); err != nil {
		return fmt.Errorf("confirm order: %w", err)
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("confirm order: update: %w", err)
	}

	evt, err := events.NewEnvelope(domain.EventOrderConfirmed, "order-service", 1, domain.OrderConfirmedEvent{
		OrderID: order.ID,
	})
	if err != nil {
		return fmt.Errorf("confirm order: build event: %w", err)
	}

	if err := uc.publisher.Publish(ctx, domain.EventOrderConfirmed, evt); err != nil {
		return fmt.Errorf("confirm order: publish event: %w", err)
	}

	return nil
}
