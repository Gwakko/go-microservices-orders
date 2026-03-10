package infra

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/gwakko/go-microservices-orders/pkg/events"
)

// NATSPublisher implements events.Publisher for NATS JetStream.
type NATSPublisher struct {
	js nats.JetStreamContext
}

// NewNATSPublisher creates a new NATSPublisher.
func NewNATSPublisher(js nats.JetStreamContext) *NATSPublisher {
	return &NATSPublisher{js: js}
}

// Publish marshals the envelope to JSON and publishes it to the given NATS subject.
func (p *NATSPublisher) Publish(ctx context.Context, subject string, envelope *events.Envelope) error {
	data, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("nats.Publish: marshal envelope: %w", err)
	}

	_, err = p.js.Publish(subject, data)
	if err != nil {
		return fmt.Errorf("nats.Publish: publish to %s: %w", subject, err)
	}

	return nil
}
