package api

import "time"

// CreateOrderRequest is the request DTO for creating an order.
type CreateOrderRequest struct {
	UserID         string              `json:"user_id"`
	Items          []OrderItemRequest  `json:"items"`
	IdempotencyKey string              `json:"idempotency_key,omitempty"`
}

// OrderItemRequest represents a single item in a create-order request.
type OrderItemRequest struct {
	ProductID  string `json:"product_id"`
	Name       string `json:"name"`
	Quantity   int    `json:"quantity"`
	PriceCents int64  `json:"price_cents"`
}

// OrderResponse is the response DTO for an order.
type OrderResponse struct {
	ID             string              `json:"id"`
	UserID         string              `json:"user_id"`
	Status         string              `json:"status"`
	TotalCents     int64               `json:"total_cents"`
	Items          []OrderItemResponse `json:"items"`
	IdempotencyKey string              `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

// OrderItemResponse represents a single item in an order response.
type OrderItemResponse struct {
	ProductID  string `json:"product_id"`
	Name       string `json:"name"`
	Quantity   int    `json:"quantity"`
	PriceCents int64  `json:"price_cents"`
}
