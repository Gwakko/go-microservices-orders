package api

import (
	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// CreateRequestToDomain maps a CreateOrderRequest DTO to domain OrderItem slice and metadata.
func CreateRequestToDomain(dto *CreateOrderRequest) (types.UserID, []domain.OrderItem, string) {
	items := make([]domain.OrderItem, len(dto.Items))
	for i, item := range dto.Items {
		items[i] = domain.OrderItem{
			ProductID: item.ProductID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			Price:     types.Money(item.PriceCents),
		}
	}
	return types.UserID(dto.UserID), items, dto.IdempotencyKey
}

// OrderToResponse maps a domain Order to an OrderResponse DTO.
func OrderToResponse(order *domain.Order) *OrderResponse {
	return &OrderResponse{
		ID:             order.ID.String(),
		UserID:         order.UserID.String(),
		Status:         string(order.Status),
		TotalCents:     order.Total.Cents(),
		Items:          OrderItemsToResponse(order.Items),
		IdempotencyKey: order.IdempotencyKey,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
	}
}

// OrderItemsToResponse maps domain OrderItems to response DTOs.
func OrderItemsToResponse(items []domain.OrderItem) []OrderItemResponse {
	out := make([]OrderItemResponse, len(items))
	for i, item := range items {
		out[i] = OrderItemResponse{
			ProductID:  item.ProductID,
			Name:       item.Name,
			Quantity:   item.Quantity,
			PriceCents: item.Price.Cents(),
		}
	}
	return out
}

// ResponseToOrderItems maps response DTOs back to domain OrderItems.
func ResponseToOrderItems(items []OrderItemResponse) []domain.OrderItem {
	out := make([]domain.OrderItem, len(items))
	for i, item := range items {
		out[i] = domain.OrderItem{
			ProductID: item.ProductID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			Price:     types.Money(item.PriceCents),
		}
	}
	return out
}
