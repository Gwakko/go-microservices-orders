package domain

import (
	"context"

	"github.com/gwakko/go-microservices-orders/pkg/pagination"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Save(ctx context.Context, order *Order) error
	Update(ctx context.Context, order *Order) error
	FindByID(ctx context.Context, id types.OrderID) (*Order, error)
	FindByUserID(ctx context.Context, userID types.UserID, page pagination.Page) ([]*Order, int64, error)
	FindByIdempotencyKey(ctx context.Context, key string) (*Order, error)
}
