package domain

import (
	"time"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// Event type constants.
const (
	EventOrderCreated   = "orders.created"
	EventOrderConfirmed = "orders.confirmed"
	EventOrderPaid      = "orders.paid"
	EventOrderCancelled = "orders.cancelled"
	EventOrderFailed    = "orders.failed"
)

// OrderCreatedEvent is published when a new order is created.
type OrderCreatedEvent struct {
	OrderID   types.OrderID  `json:"order_id"`
	UserID    types.UserID   `json:"user_id"`
	Total     types.Money    `json:"total"`
	Items     []OrderItem    `json:"items"`
	CreatedAt time.Time      `json:"created_at"`
}

// OrderConfirmedEvent is published when an order is confirmed.
type OrderConfirmedEvent struct {
	OrderID types.OrderID `json:"order_id"`
}

// OrderPaidEvent is published when an order is marked as paid.
type OrderPaidEvent struct {
	OrderID types.OrderID `json:"order_id"`
	UserID  types.UserID  `json:"user_id"`
}

// OrderCancelledEvent is published when an order is cancelled.
type OrderCancelledEvent struct {
	OrderID types.OrderID `json:"order_id"`
	UserID  types.UserID  `json:"user_id"`
	Reason  string        `json:"reason"`
}

// OrderFailedEvent is published when an order fails.
type OrderFailedEvent struct {
	OrderID types.OrderID `json:"order_id"`
	Reason  string        `json:"reason"`
}
