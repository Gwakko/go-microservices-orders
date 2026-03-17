package domain

import (
	"context"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// PaymentGateway represents an external payment provider (Stripe-like).
type PaymentGateway interface {
	Charge(ctx context.Context, req ChargeRequest) (*ChargeResult, error)
}

// ChargeRequest contains the parameters for charging a payment.
type ChargeRequest struct {
	OrderID  types.OrderID
	Amount   types.Money
	Currency string
}

// ChargeResult contains the outcome of a charge attempt.
type ChargeResult struct {
	GatewayRef string
	Success    bool
	Error      string
}
