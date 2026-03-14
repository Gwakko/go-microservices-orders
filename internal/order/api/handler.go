package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gwakko/go-microservices-orders/internal/order/app"
	"github.com/gwakko/go-microservices-orders/internal/order/domain"
	apperrors "github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/pagination"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// Handler holds HTTP handlers for the order API.
type Handler struct {
	createUC  *app.CreateOrderUseCase
	confirmUC *app.ConfirmOrderUseCase
	cancelUC  *app.CancelOrderUseCase
	repo      domain.OrderRepository
}

// NewHandler creates a new Handler.
func NewHandler(
	createUC *app.CreateOrderUseCase,
	confirmUC *app.ConfirmOrderUseCase,
	cancelUC *app.CancelOrderUseCase,
	repo domain.OrderRepository,
) *Handler {
	return &Handler{
		createUC:  createUC,
		confirmUC: confirmUC,
		cancelUC:  cancelUC,
		repo:      repo,
	}
}

// RegisterRoutes registers HTTP routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", h.GetOrder)
	mux.HandleFunc("GET /orders", h.ListOrders)
	mux.HandleFunc("POST /orders/{id}/confirm", h.ConfirmOrder)
	mux.HandleFunc("POST /orders/{id}/cancel", h.CancelOrder)
}

// CreateOrder handles POST /orders.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var dto CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
		return
	}

	// Use Idempotency-Key header if not provided in body.
	if dto.IdempotencyKey == "" {
		dto.IdempotencyKey = r.Header.Get("Idempotency-Key")
	}

	if err := dto.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	userID, items, idempotencyKey := CreateRequestToDomain(&dto)

	order, err := h.createUC.Execute(r.Context(), app.CreateOrderRequest{
		UserID:         userID,
		Items:          items,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, OrderToResponse(order))
}

// GetOrder handles GET /orders/{id}.
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "order id is required")
		return
	}

	order, err := h.repo.FindByID(r.Context(), types.OrderID(id))
	if err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, OrderToResponse(order))
}

// ListOrders handles GET /orders?user_id=xxx&offset=0&limit=20.
func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page := pagination.NewPage(offset, limit)

	orders, total, err := h.repo.FindByUserID(r.Context(), types.UserID(userID), page)
	if err != nil {
		mapError(w, err)
		return
	}

	responses := make([]*OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = OrderToResponse(o)
	}

	result := pagination.NewResult(responses, total, page)
	writeJSON(w, http.StatusOK, result)
}

// ConfirmOrder handles POST /orders/{id}/confirm.
func (h *Handler) ConfirmOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "order id is required")
		return
	}

	if err := h.confirmUC.Execute(r.Context(), types.OrderID(id)); err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed"})
}

// CancelOrder handles POST /orders/{id}/cancel.
func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "order id is required")
		return
	}

	if err := h.cancelUC.Execute(r.Context(), app.CancelOrderRequest{
		OrderID: types.OrderID(id),
	}); err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

// writeError writes an error JSON response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// mapError maps domain/app errors to HTTP status codes.
func mapError(w http.ResponseWriter, err error) {
	var domainErr *apperrors.DomainError
	if apperrors.As(err, &domainErr) {
		switch domainErr.Code {
		case apperrors.CodeNotFound:
			writeError(w, http.StatusNotFound, domainErr.Message)
			return
		case apperrors.CodeConflict:
			writeError(w, http.StatusConflict, domainErr.Message)
			return
		case apperrors.CodeValidation:
			writeError(w, http.StatusUnprocessableEntity, domainErr.Message)
			return
		}
	}

	slog.Error("internal error", "error", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
