package infra

import (
	"context"
	"log/slog"

	"github.com/gwakko/go-microservices-orders/internal/notification/domain"
)

// PushStub is a stub implementation of domain.Channel that logs instead of sending push notifications.
type PushStub struct{}

// NewPushStub creates a new PushStub.
func NewPushStub() *PushStub {
	return &PushStub{}
}

// Send logs the push notification that would be sent.
func (p *PushStub) Send(_ context.Context, notification *domain.Notification) error {
	slog.Info("PUSH: would send notification",
		"user_id", notification.UserID,
		"title", notification.Title,
		"notification_id", notification.ID,
	)
	return nil
}
