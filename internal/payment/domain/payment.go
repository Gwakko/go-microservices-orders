package domain

import (
	"time"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// PaymentStatus represents the lifecycle state of a payment.
type PaymentStatus string

const (
	StatusPending   PaymentStatus = "pending"
	StatusCompleted PaymentStatus = "completed"
	StatusFailed    PaymentStatus = "failed"
)

// Payment represents a payment for an order.
type Payment struct {
	ID           types.PaymentID
	OrderID      types.OrderID
	Amount       types.Money
	Currency     string
	Status       PaymentStatus
	GatewayRef   string
	ErrorMessage string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewPayment creates a new Payment in pending status.
func NewPayment(id types.PaymentID, orderID types.OrderID, amount types.Money, currency string) *Payment {
	now := time.Now().UTC()
	return &Payment{
		ID:        id,
		OrderID:   orderID,
		Amount:    amount,
		Currency:  currency,
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// MarkCompleted transitions the payment to completed with a gateway reference.
func (p *Payment) MarkCompleted(gatewayRef string) {
	p.Status = StatusCompleted
	p.GatewayRef = gatewayRef
	p.UpdatedAt = time.Now().UTC()
}

// MarkFailed transitions the payment to failed with an error message.
func (p *Payment) MarkFailed(errMsg string) {
	p.Status = StatusFailed
	p.ErrorMessage = errMsg
	p.UpdatedAt = time.Now().UTC()
}
