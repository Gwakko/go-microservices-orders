package infra

import (
	"context"
	"log/slog"

	"github.com/gwakko/go-microservices-orders/internal/notification/domain"
)

// EmailStub is a stub implementation of domain.Channel that logs instead of sending emails.
type EmailStub struct{}

// NewEmailStub creates a new EmailStub.
func NewEmailStub() *EmailStub {
	return &EmailStub{}
}

// Send logs the email notification that would be sent.
func (e *EmailStub) Send(_ context.Context, notification *domain.Notification) error {
	slog.Info("EMAIL: would send notification",
		"user_id", notification.UserID,
		"title", notification.Title,
		"notification_id", notification.ID,
	)
	return nil
}
