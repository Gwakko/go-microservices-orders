package domain

import (
	"fmt"
	"time"

	apperrors "github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

type OrderStatus string

const (
	StatusPending    OrderStatus = "pending"
	StatusConfirmed  OrderStatus = "confirmed"
	StatusProcessing OrderStatus = "processing"
	StatusPaid       OrderStatus = "paid"
	StatusCancelled  OrderStatus = "cancelled"
	StatusFailed     OrderStatus = "failed"
)

type OrderItem struct {
	ProductID string
	Name      string
	Quantity  int
	Price     types.Money
}

type Order struct {
	ID             types.OrderID
	UserID         types.UserID
	Status         OrderStatus
	Total          types.Money
	Items          []OrderItem
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NewOrder creates a new order in pending status.
func NewOrder(id types.OrderID, userID types.UserID, items []OrderItem, idempotencyKey string) (*Order, error) {
	if err := id.Validate(); err != nil {
		return nil, fmt.Errorf("new order: %w", err)
	}
	if err := userID.Validate(); err != nil {
		return nil, fmt.Errorf("new order: %w", err)
	}
	if len(items) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "order must have at least one item")
	}

	now := time.Now().UTC()
	o := &Order{
		ID:             id,
		UserID:         userID,
		Status:         StatusPending,
		Items:          items,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	o.CalculateTotal()
	return o, nil
}

// CalculateTotal computes the order total from its items.
func (o *Order) CalculateTotal() {
	var total types.Money
	for _, item := range o.Items {
		total = total.Add(item.Price.Mul(item.Quantity))
	}
	o.Total = total
}

// Confirm transitions the order from pending to confirmed.
func (o *Order) Confirm() error {
	if o.Status != StatusPending {
		return apperrors.New(apperrors.CodeValidation,
			fmt.Sprintf("cannot confirm order in %q status", o.Status))
	}
	o.Status = StatusConfirmed
	o.UpdatedAt = time.Now().UTC()
	return nil
}

// StartProcessing transitions the order from confirmed to processing.
func (o *Order) StartProcessing() error {
	if o.Status != StatusConfirmed {
		return apperrors.New(apperrors.CodeValidation,
			fmt.Sprintf("cannot start processing order in %q status", o.Status))
	}
	o.Status = StatusProcessing
	o.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkPaid transitions the order from processing to paid.
func (o *Order) MarkPaid() error {
	if o.Status != StatusProcessing {
		return apperrors.New(apperrors.CodeValidation,
			fmt.Sprintf("cannot mark order as paid in %q status", o.Status))
	}
	o.Status = StatusPaid
	o.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkFailed transitions the order from processing to failed.
func (o *Order) MarkFailed() error {
	if o.Status != StatusProcessing {
		return apperrors.New(apperrors.CodeValidation,
			fmt.Sprintf("cannot mark order as failed in %q status", o.Status))
	}
	o.Status = StatusFailed
	o.UpdatedAt = time.Now().UTC()
	return nil
}

// Cancel transitions the order to cancelled. Only pending or confirmed orders can be cancelled.
func (o *Order) Cancel() error {
	if o.Status != StatusPending && o.Status != StatusConfirmed {
		return apperrors.New(apperrors.CodeValidation,
			fmt.Sprintf("cannot cancel order in %q status", o.Status))
	}
	o.Status = StatusCancelled
	o.UpdatedAt = time.Now().UTC()
	return nil
}
