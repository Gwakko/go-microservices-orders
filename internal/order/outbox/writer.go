package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// Write inserts a new outbox record within the given transaction.
func Write(ctx context.Context, tx *sql.Tx, aggregateID, eventType string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("outbox.Write: marshal payload: %w", err)
	}

	id := uuid.NewString()
	query := `
		INSERT INTO outbox (id, aggregate_id, event_type, payload)
		VALUES ($1, $2, $3, $4)`

	_, err = tx.ExecContext(ctx, query, id, aggregateID, eventType, data)
	if err != nil {
		return fmt.Errorf("outbox.Write: insert: %w", err)
	}

	return nil
}
