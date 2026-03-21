package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gwakko/go-microservices-orders/internal/payment/domain"
	"github.com/gwakko/go-microservices-orders/internal/payment/infra"
	"github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/types"
	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

// OrderCreatedEvent is the payload of the orders.created event.
type OrderCreatedEvent struct {
	OrderID  string `json:"order_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// PaymentCompletedEvent is published when a payment succeeds.
type PaymentCompletedEvent struct {
	PaymentID  string `json:"payment_id"`
	OrderID    string `json:"order_id"`
	GatewayRef string `json:"gateway_ref"`
}

// PaymentFailedEvent is published when a payment fails.
type PaymentFailedEvent struct {
	PaymentID string `json:"payment_id"`
	OrderID   string `json:"order_id"`
	Reason    string `json:"reason"`
}

// ProcessPaymentUseCase handles payment processing for incoming orders.
type ProcessPaymentUseCase struct {
	repo      domain.PaymentRepository
	gateway   domain.PaymentGateway
	publisher events.Publisher
	keygen    keygenpb.KeyGenServiceClient
}

// NewProcessPaymentUseCase creates a new ProcessPaymentUseCase.
func NewProcessPaymentUseCase(
	repo domain.PaymentRepository,
	gateway domain.PaymentGateway,
	publisher events.Publisher,
	keygen keygenpb.KeyGenServiceClient,
) *ProcessPaymentUseCase {
	return &ProcessPaymentUseCase{
		repo:      repo,
		gateway:   gateway,
		publisher: publisher,
		keygen:    keygen,
	}
}

// HandleOrderCreated processes an order.created event envelope.
func (uc *ProcessPaymentUseCase) HandleOrderCreated(ctx context.Context, envelope *events.Envelope) error {
	var evt OrderCreatedEvent
	if err := json.Unmarshal(envelope.Data, &evt); err != nil {
		return fmt.Errorf("process_payment.HandleOrderCreated: unmarshal: %w", err)
	}

	orderID := types.OrderID(evt.OrderID)

	// Idempotency: check if payment already exists for this order
	existing, err := uc.repo.FindByOrderID(ctx, orderID)
	if err != nil && !errors.Is(err, errors.ErrNotFound) {
		return fmt.Errorf("process_payment.HandleOrderCreated: find existing: %w", err)
	}
	if existing != nil {
		slog.Info("payment already exists for order, skipping", "order_id", evt.OrderID, "payment_id", existing.ID)
		return nil
	}

	// Generate payment ID via keygen gRPC
	idResp, err := uc.keygen.GenerateID(ctx, &keygenpb.GenerateIDRequest{Prefix: "pay"})
	if err != nil {
		return fmt.Errorf("process_payment.HandleOrderCreated: generate id: %w", err)
	}
	paymentID := types.PaymentID(idResp.GetId())

	// Create payment record
	payment := domain.NewPayment(paymentID, orderID, types.Money(evt.Amount), evt.Currency)
	if err := uc.repo.Save(ctx, payment); err != nil {
		return fmt.Errorf("process_payment.HandleOrderCreated: save: %w", err)
	}

	// Charge via gateway with retry
	var chargeResult *domain.ChargeResult
	chargeErr := infra.WithRetry(ctx, 3, 200*time.Millisecond, func() error {
		result, err := uc.gateway.Charge(ctx, domain.ChargeRequest{
			OrderID:  orderID,
			Amount:   payment.Amount,
			Currency: payment.Currency,
		})
		if err != nil {
			return err
		}
		chargeResult = result
		if !result.Success {
			return fmt.Errorf("gateway declined: %s", result.Error)
		}
		return nil
	})

	if chargeErr != nil || chargeResult == nil || !chargeResult.Success {
		errMsg := "unknown error"
		if chargeErr != nil {
			errMsg = chargeErr.Error()
		} else if chargeResult != nil {
			errMsg = chargeResult.Error
		}

		payment.MarkFailed(errMsg)
		if err := uc.repo.Update(ctx, payment); err != nil {
			return fmt.Errorf("process_payment.HandleOrderCreated: update failed: %w", err)
		}

		return uc.publishFailed(ctx, payment)
	}

	payment.MarkCompleted(chargeResult.GatewayRef)
	if err := uc.repo.Update(ctx, payment); err != nil {
		return fmt.Errorf("process_payment.HandleOrderCreated: update completed: %w", err)
	}

	return uc.publishCompleted(ctx, payment)
}

func (uc *ProcessPaymentUseCase) publishCompleted(ctx context.Context, payment *domain.Payment) error {
	env, err := events.NewEnvelope("payments.completed", "payment-service", 1, PaymentCompletedEvent{
		PaymentID:  payment.ID.String(),
		OrderID:    payment.OrderID.String(),
		GatewayRef: payment.GatewayRef,
	})
	if err != nil {
		return fmt.Errorf("process_payment.publishCompleted: %w", err)
	}

	if err := uc.publisher.Publish(ctx, "payments.completed", env); err != nil {
		return fmt.Errorf("process_payment.publishCompleted: publish: %w", err)
	}

	slog.Info("payment completed", "payment_id", payment.ID, "order_id", payment.OrderID)
	return nil
}

func (uc *ProcessPaymentUseCase) publishFailed(ctx context.Context, payment *domain.Payment) error {
	env, err := events.NewEnvelope("payments.failed", "payment-service", 1, PaymentFailedEvent{
		PaymentID: payment.ID.String(),
		OrderID:   payment.OrderID.String(),
		Reason:    payment.ErrorMessage,
	})
	if err != nil {
		return fmt.Errorf("process_payment.publishFailed: %w", err)
	}

	if err := uc.publisher.Publish(ctx, "payments.failed", env); err != nil {
		return fmt.Errorf("process_payment.publishFailed: publish: %w", err)
	}

	slog.Warn("payment failed", "payment_id", payment.ID, "order_id", payment.OrderID, "reason", payment.ErrorMessage)
	return nil
}
