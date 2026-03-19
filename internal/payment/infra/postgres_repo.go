package infra

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gwakko/go-microservices-orders/internal/payment/domain"
	"github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// PostgresPaymentRepository implements domain.PaymentRepository using database/sql.
type PostgresPaymentRepository struct {
	db *sql.DB
}

// NewPostgresPaymentRepository creates a new PostgresPaymentRepository.
func NewPostgresPaymentRepository(db *sql.DB) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{db: db}
}

func (r *PostgresPaymentRepository) Save(ctx context.Context, payment *domain.Payment) error {
	query := `
		INSERT INTO payments (id, order_id, amount, currency, status, gateway_ref, error_message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.ExecContext(ctx, query,
		payment.ID.String(),
		payment.OrderID.String(),
		payment.Amount.Cents(),
		payment.Currency,
		string(payment.Status),
		payment.GatewayRef,
		payment.ErrorMessage,
		payment.CreatedAt,
		payment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("postgres.Save: %w", err)
	}
	return nil
}

func (r *PostgresPaymentRepository) Update(ctx context.Context, payment *domain.Payment) error {
	query := `
		UPDATE payments
		SET status = $1, gateway_ref = $2, error_message = $3, updated_at = $4
		WHERE id = $5`

	result, err := r.db.ExecContext(ctx, query,
		string(payment.Status),
		payment.GatewayRef,
		payment.ErrorMessage,
		payment.UpdatedAt,
		payment.ID.String(),
	)
	if err != nil {
		return fmt.Errorf("postgres.Update: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres.Update: rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("postgres.Update: %w", errors.ErrNotFound)
	}
	return nil
}

func (r *PostgresPaymentRepository) FindByID(ctx context.Context, id types.PaymentID) (*domain.Payment, error) {
	query := `
		SELECT id, order_id, amount, currency, status, gateway_ref, error_message, created_at, updated_at
		FROM payments WHERE id = $1`

	payment, err := r.scanPayment(r.db.QueryRowContext(ctx, query, id.String()))
	if err != nil {
		return nil, fmt.Errorf("postgres.FindByID: %w", err)
	}
	return payment, nil
}

func (r *PostgresPaymentRepository) FindByOrderID(ctx context.Context, orderID types.OrderID) (*domain.Payment, error) {
	query := `
		SELECT id, order_id, amount, currency, status, gateway_ref, error_message, created_at, updated_at
		FROM payments WHERE order_id = $1`

	payment, err := r.scanPayment(r.db.QueryRowContext(ctx, query, orderID.String()))
	if err != nil {
		return nil, fmt.Errorf("postgres.FindByOrderID: %w", err)
	}
	return payment, nil
}

func (r *PostgresPaymentRepository) scanPayment(row *sql.Row) (*domain.Payment, error) {
	var (
		p        domain.Payment
		id       string
		orderID  string
		amount   int64
		status   string
		created  time.Time
		updated  time.Time
	)

	err := row.Scan(&id, &orderID, &amount, &p.Currency, &status, &p.GatewayRef, &p.ErrorMessage, &created, &updated)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrNotFound
		}
		return nil, fmt.Errorf("scanPayment: %w", err)
	}

	p.ID = types.PaymentID(id)
	p.OrderID = types.OrderID(orderID)
	p.Amount = types.Money(amount)
	p.Status = domain.PaymentStatus(status)
	p.CreatedAt = created
	p.UpdatedAt = updated
	return &p, nil
}
