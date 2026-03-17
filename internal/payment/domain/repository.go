package domain

import (
	"context"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// PaymentRepository defines persistence operations for payments.
type PaymentRepository interface {
	Save(ctx context.Context, payment *Payment) error
	Update(ctx context.Context, payment *Payment) error
	FindByID(ctx context.Context, id types.PaymentID) (*Payment, error)
	FindByOrderID(ctx context.Context, orderID types.OrderID) (*Payment, error)
}
