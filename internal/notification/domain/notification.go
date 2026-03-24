package domain

import (
	"context"
	"time"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// NotificationType identifies the kind of notification.
type NotificationType string

const (
	TypeOrderPaid      NotificationType = "order.paid"
	TypeOrderFailed    NotificationType = "order.failed"
	TypeOrderConfirmed NotificationType = "order.confirmed"
	TypeOrderCancelled NotificationType = "order.cancelled"
)

// Notification represents a user-facing notification.
type Notification struct {
	ID        string
	UserID    types.UserID
	Type      NotificationType
	Title     string
	Body      string
	Metadata  map[string]string
	CreatedAt time.Time
}

// Channel is a delivery mechanism for notifications (email, push, etc.).
type Channel interface {
	Send(ctx context.Context, notification *Notification) error
}
