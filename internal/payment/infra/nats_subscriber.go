package infra

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/nats-io/nats.go/jetstream"
)

// NATSSubscriber subscribes to NATS JetStream subjects and dispatches to handlers.
type NATSSubscriber struct {
	js jetstream.JetStream
}

// NewNATSSubscriber creates a new NATSSubscriber.
func NewNATSSubscriber(js jetstream.JetStream) *NATSSubscriber {
	return &NATSSubscriber{js: js}
}

// Subscribe creates a durable consumer for the given stream/subject and processes messages.
func (s *NATSSubscriber) Subscribe(ctx context.Context, streamName, subject, consumerName string, handler events.Handler) error {
	consumer, err := s.js.CreateOrUpdateConsumer(ctx, streamName, jetstream.ConsumerConfig{
		Durable:       consumerName,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("nats_subscriber.Subscribe: create consumer: %w", err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			msgs, err := consumer.Fetch(1, jetstream.FetchMaxWait(5000000000)) // 5s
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
