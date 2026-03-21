package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gwakko/go-microservices-orders/internal/payment/domain"
	"github.com/gwakko/go-microservices-orders/pkg/errors"
	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// Handler provides HTTP handlers for payment queries.
type Handler struct {
	repo domain.PaymentRepository
}

// NewHandler creates a new Handler.
func NewHandler(repo domain.PaymentRepository) *Handler {
	return &Handler{repo: repo}
}

// RegisterRoutes registers payment routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /payments/{id}", h.GetPayment)
	mux.HandleFunc("GET /payments/order/{orderID}", h.GetPaymentByOrderID)
}

// GetPayment handles GET /payments/{id}.
func (h *Handler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing payment id")
		return
	}

	payment, err := h.repo.FindByID(r.Context(), types.PaymentID(id))
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			writeError(w, http.StatusNotFound, "payment not found")
			return
		}
		slog.Error("handler.GetPayment", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, ToPaymentResponse(payment))
}

// GetPaymentByOrderID handles GET /payments/order/{orderID}.
func (h *Handler) GetPaymentByOrderID(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderID")
	if orderID == "" {
		writeError(w, http.StatusBadRequest, "missing order id")
		return
	}

	payment, err := h.repo.FindByOrderID(r.Context(), types.OrderID(orderID))
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			writeError(w, http.StatusNotFound, "payment not found for order")
			return
		}
		slog.Error("handler.GetPaymentByOrderID", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, ToPaymentResponse(payment))
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("writeJSON: encode error", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
