package api

import "github.com/gwakko/go-microservices-orders/internal/payment/domain"

// ToPaymentResponse maps a domain Payment to a PaymentResponse DTO.
func ToPaymentResponse(p *domain.Payment) PaymentResponse {
	return PaymentResponse{
		ID:           p.ID.String(),
		OrderID:      p.OrderID.String(),
		Amount:       p.Amount.String(),
		Currency:     p.Currency,
		Status:       string(p.Status),
		GatewayRef:   p.GatewayRef,
		ErrorMessage: p.ErrorMessage,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}
