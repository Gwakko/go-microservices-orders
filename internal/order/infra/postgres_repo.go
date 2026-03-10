package infra

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	apperrors "github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/pagination"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// PostgresRepository implements domain.OrderRepository using database/sql.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// DB returns the underlying database connection for transaction support.
func (r *PostgresRepository) DB() *sql.DB {
	return r.db
}

// itemJSON is the JSON-serializable representation of an order item stored in JSONB.
type itemJSON struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	PriceCents int64 `json:"price_cents"`
}

func marshalItems(items []domain.OrderItem) ([]byte, error) {
	out := make([]itemJSON, len(items))
	for i, item := range items {
		out[i] = itemJSON{
			ProductID:  item.ProductID,
			Name:       item.Name,
			Quantity:   item.Quantity,
			PriceCents: item.Price.Cents(),
		}
	}
	data, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("marshalItems: %w", err)
	}
	return data, nil
}

func unmarshalItems(data []byte) ([]domain.OrderItem, error) {
	var raw []itemJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("unmarshalItems: %w", err)
	}
	items := make([]domain.OrderItem, len(raw))
	for i, r := range raw {
		items[i] = domain.OrderItem{
			ProductID: r.ProductID,
			Name:      r.Name,
			Quantity:  r.Quantity,
			Price:     types.Money(r.PriceCents),
		}
	}
	return items, nil
}

// Save inserts a new order into the database.
func (r *PostgresRepository) Save(ctx context.Context, order *domain.Order) error {
	itemsJSON, err := marshalItems(order.Items)
	if err != nil {
		return fmt.Errorf("postgres.Save: %w", err)
	}

	query := `
		INSERT INTO orders (id, user_id, status, total_cents, items, idempotency_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = r.db.ExecContext(ctx, query,
		order.ID.String(),
		order.UserID.String(),
		string(order.Status),
		order.Total.Cents(),
		itemsJSON,
		nullString(order.IdempotencyKey),
		order.CreatedAt,
		order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("postgres.Save: %w", err)
	}
	return nil
}

// Update updates the status, total, and updated_at of an existing order.
func (r *PostgresRepository) Update(ctx context.Context, order *domain.Order) error {
	query := `UPDATE orders SET status = $1, total_cents = $2, updated_at = $3 WHERE id = $4`

	result, err := r.db.ExecContext(ctx, query,
		string(order.Status),
		order.Total.Cents(),
		order.UpdatedAt,
		order.ID.String(),
	)
	if err != nil {
		return fmt.Errorf("postgres.Update: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres.Update: rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("postgres.Update: %w", apperrors.ErrNotFound)
	}
	return nil
}

// FindByID retrieves an order by its ID.
func (r *PostgresRepository) FindByID(ctx context.Context, id types.OrderID) (*domain.Order, error) {
	query := `
		SELECT id, user_id, status, total_cents, items, idempotency_key, created_at, updated_at
		FROM orders WHERE id = $1`

	order, err := r.scanOrder(r.db.QueryRowContext(ctx, query, id.String()))
	if err != nil {
		return nil, fmt.Errorf("postgres.FindByID: %w", err)
	}
	return order, nil
}

// FindByUserID retrieves orders for a user with pagination.
func (r *PostgresRepository) FindByUserID(ctx context.Context, userID types.UserID, page pagination.Page) ([]*domain.Order, int64, error) {
	countQuery := `SELECT COUNT(*) FROM orders WHERE user_id = $1`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, userID.String()).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("postgres.FindByUserID: count: %w", err)
	}

	query := `
		SELECT id, user_id, status, total_cents, items, idempotency_key, created_at, updated_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC
		OFFSET $2 LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, userID.String(), page.Offset, page.Limit)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres.FindByUserID: query: %w", err)
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		order, err := r.scanOrderFromRows(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres.FindByUserID: scan: %w", err)
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres.FindByUserID: rows: %w", err)
	}

	return orders, total, nil
}

// FindByIdempotencyKey retrieves an order by its idempotency key.
func (r *PostgresRepository) FindByIdempotencyKey(ctx context.Context, key string) (*domain.Order, error) {
	query := `
		SELECT id, user_id, status, total_cents, items, idempotency_key, created_at, updated_at
		FROM orders WHERE idempotency_key = $1`

	order, err := r.scanOrder(r.db.QueryRowContext(ctx, query, key))
	if err != nil {
		return nil, fmt.Errorf("postgres.FindByIdempotencyKey: %w", err)
	}
	return order, nil
}

// scanOrder scans a single row into an Order.
func (r *PostgresRepository) scanOrder(row *sql.Row) (*domain.Order, error) {
	var (
		o              domain.Order
		id, userID     string
		status         string
		totalCents     int64
		itemsRaw       []byte
		idempotencyKey sql.NullString
		createdAt      time.Time
		updatedAt      time.Time
	)

	err := row.Scan(&id, &userID, &status, &totalCents, &itemsRaw, &idempotencyKey, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("scanOrder: %w", err)
	}

	items, err := unmarshalItems(itemsRaw)
	if err != nil {
		return nil, fmt.Errorf("scanOrder: %w", err)
	}

	o.ID = types.OrderID(id)
	o.UserID = types.UserID(userID)
	o.Status = domain.OrderStatus(status)
	o.Total = types.Money(totalCents)
	o.Items = items
	if idempotencyKey.Valid {
		o.IdempotencyKey = idempotencyKey.String
	}
	o.CreatedAt = createdAt
	o.UpdatedAt = updatedAt

	return &o, nil
}

// scanOrderFromRows scans from sql.Rows into an Order.
func (r *PostgresRepository) scanOrderFromRows(rows *sql.Rows) (*domain.Order, error) {
	var (
		o              domain.Order
		id, userID     string
		status         string
		totalCents     int64
		itemsRaw       []byte
		idempotencyKey sql.NullString
		createdAt      time.Time
		updatedAt      time.Time
	)

	err := rows.Scan(&id, &userID, &status, &totalCents, &itemsRaw, &idempotencyKey, &createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("scanOrderFromRows: %w", err)
	}

	items, err := unmarshalItems(itemsRaw)
	if err != nil {
		return nil, fmt.Errorf("scanOrderFromRows: %w", err)
	}

	o.ID = types.OrderID(id)
	o.UserID = types.UserID(userID)
	o.Status = domain.OrderStatus(status)
	o.Total = types.Money(totalCents)
	o.Items = items
	if idempotencyKey.Valid {
		o.IdempotencyKey = idempotencyKey.String
	}
	o.CreatedAt = createdAt
	o.UpdatedAt = updatedAt

	return &o, nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
