package app

import (
	"context"
	"fmt"

	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	apperrors "github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// IDGenerator generates unique IDs via the keygen service.
type IDGenerator interface {
	Generate(ctx context.Context, prefix string) (string, error)
}

// CreateOrderRequest holds the input for creating an order.
type CreateOrderRequest struct {
	UserID         types.UserID
	Items          []domain.OrderItem
	IdempotencyKey string
}

// CreateOrderUseCase handles order creation.
type CreateOrderUseCase struct {
	repo      domain.OrderRepository
	publisher events.Publisher
	idGen     IDGenerator
}

// NewCreateOrderUseCase creates a new CreateOrderUseCase.
func NewCreateOrderUseCase(repo domain.OrderRepository, publisher events.Publisher, idGen IDGenerator) *CreateOrderUseCase {
	return &CreateOrderUseCase{
		repo:      repo,
		publisher: publisher,
		idGen:     idGen,
	}
}

// Execute creates a new order, checking idempotency first.
func (uc *CreateOrderUseCase) Execute(ctx context.Context, req CreateOrderRequest) (*domain.Order, error) {
	// Check idempotency key if provided.
	if req.IdempotencyKey != "" {
		existing, err := uc.repo.FindByIdempotencyKey(ctx, req.IdempotencyKey)
		if err != nil && !apperrors.Is(err, apperrors.ErrNotFound) {
			return nil, fmt.Errorf("create order: check idempotency key: %w", err)
		}
		if existing != nil {
			return existing, nil
		}
	}

	// Generate order ID via keygen service.
	rawID, err := uc.idGen.Generate(ctx, "ord")
	if err != nil {
		return nil, fmt.Errorf("create order: generate id: %w", err)
	}

	order, err := domain.NewOrder(types.OrderID(rawID), req.UserID, req.Items, req.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	if err := uc.repo.Save(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: save: %w", err)
	}

	// Publish domain event.
	evt, err := events.NewEnvelope(domain.EventOrderCreated, "order-service", 1, domain.OrderCreatedEvent{
		OrderID:   order.ID,
		UserID:    order.UserID,
		Total:     order.Total,
		Items:     order.Items,
		CreatedAt: order.CreatedAt,
	})
	if err != nil {
		return nil, fmt.Errorf("create order: build event: %w", err)
	}

	if err := uc.publisher.Publish(ctx, domain.EventOrderCreated, evt); err != nil {
		return nil, fmt.Errorf("create order: publish event: %w", err)
	}

	return order, nil
}
