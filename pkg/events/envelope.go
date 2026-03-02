package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Envelope wraps every domain event with metadata for routing, versioning, and deduplication.
type Envelope struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Version   int             `json:"version"`
	Source    string          `json:"source"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

func NewEnvelope(eventType, source string, version int, data any) (*Envelope, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("events.NewEnvelope: marshal data: %w", err)
	}

	return &Envelope{
		ID:        uuid.NewString(),
		Type:      eventType,
		Version:   version,
		Source:    source,
		Timestamp: time.Now().UTC(),
		Data:      raw,
	}, nil
}

// Publisher sends events to a message broker.
type Publisher interface {
	Publish(ctx context.Context, subject string, envelope *Envelope) error
}

// Handler processes incoming events.
type Handler func(ctx context.Context, envelope *Envelope) error
