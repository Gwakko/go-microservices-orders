package infra

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/nats-io/nats.go/jetstream"
)

// NATSPublisher publishes events to NATS JetStream.
type NATSPublisher struct {
	js jetstream.JetStream
}

// NewNATSPublisher creates a new NATSPublisher.
func NewNATSPublisher(js jetstream.JetStream) *NATSPublisher {
	return &NATSPublisher{js: js}
}

func (p *NATSPublisher) Publish(ctx context.Context, subject string, envelope *events.Envelope) error {
	data, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("nats_publisher.Publish: marshal: %w", err)
	}

	_, err = p.js.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("nats_publisher.Publish: publish to %s: %w", subject, err)
	}
	return nil
}
