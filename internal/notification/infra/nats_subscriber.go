package infra

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/gwakko/go-microservices-orders/internal/notification/domain"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// orderEvent is a minimal struct to extract common fields from order events.
type orderEvent struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Reason  string `json:"reason"`
}

// NATSSubscriber subscribes to order events and dispatches notifications.
type NATSSubscriber struct {
	js       jetstream.JetStream
	hub      *Hub
	channels []domain.Channel
}

// NewNATSSubscriber creates a new NATSSubscriber.
func NewNATSSubscriber(js jetstream.JetStream, hub *Hub, channels []domain.Channel) *NATSSubscriber {
	return &NATSSubscriber{
		js:       js,
		hub:      hub,
		channels: channels,
	}
}

// SubscribeAll subscribes to all order event subjects.
func (s *NATSSubscriber) SubscribeAll(ctx context.Context) error {
	subjects := []struct {
		subject      string
		consumer     string
		notifType    domain.NotificationType
		titleFn      func(orderEvent) string
		bodyFn       func(orderEvent) string
	}{
		{
			subject:   "orders.paid",
			consumer:  "notification-orders-paid",
			notifType: domain.TypeOrderPaid,
			titleFn:   func(e orderEvent) string { return "Your order has been paid" },
			bodyFn:    func(e orderEvent) string { return fmt.Sprintf("Order %s payment confirmed.", e.OrderID) },
		},
		{
			subject:   "orders.failed",
			consumer:  "notification-orders-failed",
			notifType: domain.TypeOrderFailed,
			titleFn:   func(e orderEvent) string { return "Payment for your order failed" },
			bodyFn: func(e orderEvent) string {
				return fmt.Sprintf("Order %s payment failed: %s", e.OrderID, e.Reason)
			},
		},
		{
			subject:   "orders.confirmed",
			consumer:  "notification-orders-confirmed",
			notifType: domain.TypeOrderConfirmed,
			titleFn:   func(e orderEvent) string { return "Your order has been confirmed" },
			bodyFn:    func(e orderEvent) string { return fmt.Sprintf("Order %s has been confirmed.", e.OrderID) },
		},
		{
			subject:   "orders.cancelled",
			consumer:  "notification-orders-cancelled",
			notifType: domain.TypeOrderCancelled,
			titleFn:   func(e orderEvent) string { return "Your order has been cancelled" },
			bodyFn: func(e orderEvent) string {
				return fmt.Sprintf("Order %s has been cancelled: %s", e.OrderID, e.Reason)
			},
		},
	}

	for _, sub := range subjects {
		sub := sub // capture loop variable
		handler := func(ctx context.Context, envelope *events.Envelope) error {
			return s.handleOrderEvent(ctx, envelope, sub.notifType, sub.titleFn, sub.bodyFn)
		}

		if err := s.subscribe(ctx, "ORDERS", sub.subject, sub.consumer, handler); err != nil {
			return fmt.Errorf("nats_subscriber.SubscribeAll: subscribe %s: %w", sub.subject, err)
		}
	}

	return nil
}

func (s *NATSSubscriber) handleOrderEvent(
	ctx context.Context,
	envelope *events.Envelope,
	notifType domain.NotificationType,
	titleFn func(orderEvent) string,
	bodyFn func(orderEvent) string,
) error {
	var evt orderEvent
	if err := json.Unmarshal(envelope.Data, &evt); err != nil {
		return fmt.Errorf("nats_subscriber.handleOrderEvent: unmarshal: %w", err)
	}

	if evt.UserID == "" {
		slog.Warn("nats_subscriber: event missing user_id, skipping notification", "event_type", envelope.Type, "event_id", envelope.ID)
		return nil
	}

	userID := types.UserID(evt.UserID)

	notification := &domain.Notification{
		ID:        uuid.NewString(),
		UserID:    userID,
		Type:      notifType,
		Title:     titleFn(evt),
		Body:      bodyFn(evt),
		Metadata:  map[string]string{"order_id": evt.OrderID, "event_id": envelope.ID},
		CreatedAt: time.Now().UTC(),
	}

	// Send through hub (real-time: WebSocket/SSE)
	payload, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("nats_subscriber.handleOrderEvent: marshal notification: %w", err)
	}
	s.hub.SendToUser(userID, payload)

	// Send through additional channels (email, push stubs)
	for _, ch := range s.channels {
		if err := ch.Send(ctx, notification); err != nil {
			slog.Error("nats_subscriber: channel send error", "error", err, "notification_id", notification.ID)
		}
	}

	slog.Info("nats_subscriber: notification dispatched",
		"notification_id", notification.ID,
		"user_id", userID,
		"type", notifType,
	)

	return nil
}

func (s *NATSSubscriber) subscribe(ctx context.Context, streamName, subject, consumerName string, handler events.Handler) error {
	consumer, err := s.js.CreateOrUpdateConsumer(ctx, streamName, jetstream.ConsumerConfig{
		Durable:       consumerName,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("nats_subscriber.subscribe: create consumer: %w", err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			msgs, err := consumer.Fetch(1, jetstream.FetchMaxWait(5_000_000_000)) // 5s
			if err != nil {
				slog.Warn("nats_subscriber: fetch error", "error", err, "subject", subject)
				continue
			}

			for msg := range msgs.Messages() {
				var envelope events.Envelope
				if err := json.Unmarshal(msg.Data(), &envelope); err != nil {
					slog.Error("nats_subscriber: unmarshal error", "error", err, "subject", subject)
					_ = msg.Nak()
					continue
				}

				if err := handler(ctx, &envelope); err != nil {
					slog.Error("nats_subscriber: handler error", "error", err, "subject", subject, "event_id", envelope.ID)
					_ = msg.Nak()
					continue
				}

				if err := msg.Ack(); err != nil {
					slog.Error("nats_subscriber: ack error", "error", err, "subject", subject)
				}
			}

			if err := msgs.Error(); err != nil {
				slog.Warn("nats_subscriber: messages error", "error", err, "subject", subject)
			}
		}
	}()

	slog.Info("nats_subscriber: subscribed", "stream", streamName, "subject", subject, "consumer", consumerName)
	return nil
}
