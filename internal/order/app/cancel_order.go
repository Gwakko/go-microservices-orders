package app

import (
	"context"
	"fmt"

	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// CancelOrderRequest holds the input for cancelling an order.
type CancelOrderRequest struct {
	OrderID types.OrderID
	UserID  types.UserID
	Reason  string
}

// CancelOrderUseCase handles order cancellation.
type CancelOrderUseCase struct {
	repo      domain.OrderRepository
	publisher events.Publisher
}

// NewCancelOrderUseCase creates a new CancelOrderUseCase.
func NewCancelOrderUseCase(repo domain.OrderRepository, publisher events.Publisher) *CancelOrderUseCase {
	return &CancelOrderUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

// Execute cancels an order by its ID.
func (uc *CancelOrderUseCase) Execute(ctx context.Context, req CancelOrderRequest) error {
	order, err := uc.repo.FindByID(ctx, req.OrderID)
	if err != nil {
		return fmt.Errorf("cancel order: find: %w", err)
	}

	if err := order.Cancel(); err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("cancel order: update: %w", err)
	}

	evt, err := events.NewEnvelope(domain.EventOrderCancelled, "order-service", 1, domain.OrderCancelledEvent{
		OrderID: order.ID,
		UserID:  req.UserID,
		Reason:  req.Reason,
	})
	if err != nil {
		return fmt.Errorf("cancel order: build event: %w", err)
	}

	if err := uc.publisher.Publish(ctx, domain.EventOrderCancelled, evt); err != nil {
		return fmt.Errorf("cancel order: publish event: %w", err)
	}

	return nil
}
