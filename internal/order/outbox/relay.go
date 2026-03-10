package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gwakko/go-microservices-orders/pkg/events"
)

// Relay polls the outbox table and publishes unpublished events to NATS.
type Relay struct {
	db        *sql.DB
	publisher events.Publisher
	interval  time.Duration
	batchSize int
}

// NewRelay creates a new Relay.
func NewRelay(db *sql.DB, publisher events.Publisher, interval time.Duration, batchSize int) *Relay {
	if batchSize <= 0 {
		batchSize = 50
	}
	return &Relay{
		db:        db,
		publisher: publisher,
		interval:  interval,
		batchSize: batchSize,
	}
}

// outboxRow represents a single row from the outbox table.
type outboxRow struct {
	ID          string
	AggregateID string
	EventType   string
	Payload     json.RawMessage
	CreatedAt   time.Time
}

// Start runs the relay loop in a goroutine until the context is cancelled.
func (r *Relay) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()

		slog.Info("outbox relay started", "interval", r.interval.String(), "batch_size", r.batchSize)

		for {
			select {
			case <-ctx.Done():
				slog.Info("outbox relay stopped")
				return
			case <-ticker.C:
				if err := r.processBatch(ctx); err != nil {
					slog.Error("outbox relay: process batch failed", "error", err)
				}
			}
		}
	}()
}

// processBatch selects unpublished outbox rows, publishes them, and marks them as published.
func (r *Relay) processBatch(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("outbox.relay: begin tx: %w", err)
	}
	defer tx.Rollback()

	query := `
		SELECT id, aggregate_id, event_type, payload, created_at
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED`

	rows, err := tx.QueryContext(ctx, query, r.batchSize)
	if err != nil {
		return fmt.Errorf("outbox.relay: query: %w", err)
	}
	defer rows.Close()

	var batch []outboxRow
	for rows.Next() {
		var row outboxRow
		if err := rows.Scan(&row.ID, &row.AggregateID, &row.EventType, &row.Payload, &row.CreatedAt); err != nil {
			return fmt.Errorf("outbox.relay: scan: %w", err)
		}
		batch = append(batch, row)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("outbox.relay: rows: %w", err)
	}

	if len(batch) == 0 {
		return nil
	}

	for _, row := range batch {
		envelope, err := events.NewEnvelope(row.EventType, "order-service", 1, json.RawMessage(row.Payload))
		if err != nil {
			return fmt.Errorf("outbox.relay: build envelope for %s: %w", row.ID, err)
		}

		if err := r.publisher.Publish(ctx, row.EventType, envelope); err != nil {
			return fmt.Errorf("outbox.relay: publish %s: %w", row.ID, err)
		}

		updateQuery := `UPDATE outbox SET published_at = NOW() WHERE id = $1`
		if _, err := tx.ExecContext(ctx, updateQuery, row.ID); err != nil {
			return fmt.Errorf("outbox.relay: mark published %s: %w", row.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("outbox.relay: commit: %w", err)
	}

	slog.Info("outbox relay: published batch", "count", len(batch))
	return nil
}
