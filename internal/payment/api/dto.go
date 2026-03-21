package api

import "time"

// PaymentResponse is the API response DTO for a payment.
type PaymentResponse struct {
	ID           string `json:"id"`
	OrderID      string `json:"order_id"`
	Amount       string `json:"amount"`
	Currency     string `json:"currency"`
	Status       string `json:"status"`
	GatewayRef   string `json:"gateway_ref,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
