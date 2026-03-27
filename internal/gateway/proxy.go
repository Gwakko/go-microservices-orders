package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	commonpb "github.com/gwakko/go-microservices-orders/proto/common/v1"
	orderpb "github.com/gwakko/go-microservices-orders/proto/order/v1"
	paymentpb "github.com/gwakko/go-microservices-orders/proto/payment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ServiceProxy translates HTTP requests to gRPC calls.
type ServiceProxy struct {
	orderClient   orderpb.OrderServiceClient
	paymentClient paymentpb.PaymentServiceClient
}

// NewServiceProxy creates a proxy with gRPC clients for order and payment services.
func NewServiceProxy(oc orderpb.OrderServiceClient, pc paymentpb.PaymentServiceClient) *ServiceProxy {
	return &ServiceProxy{
		orderClient:   oc,
		paymentClient: pc,
	}
}

// CreateOrder handles POST /api/v1/orders.
func (p *ServiceProxy) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	var body struct {
		Items []struct {
			ProductID  string `json:"product_id"`
			Name       string `json:"name"`
			Quantity   int32  `json:"quantity"`
			PriceCents int64  `json:"price_cents"`
		} `json:"items"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
		return
	}

	items := make([]*orderpb.OrderItem, len(body.Items))
	for i, it := range body.Items {
		items[i] = &orderpb.OrderItem{
			ProductId:  it.ProductID,
			Name:       it.Name,
			Quantity:   it.Quantity,
			PriceCents: it.PriceCents,
		}
	}

	resp, err := p.orderClient.CreateOrder(r.Context(), &orderpb.CreateOrderRequest{
		UserId:         userID.String(),
		Items:          items,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp.GetOrder())
}

// GetOrder handles GET /api/v1/orders/{id}.
func (p *ServiceProxy) GetOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing order ID")
		return
	}

	resp, err := p.orderClient.GetOrder(r.Context(), &orderpb.GetOrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// ListUserOrders handles GET /api/v1/orders.
func (p *ServiceProxy) ListUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	resp, err := p.orderClient.ListUserOrders(r.Context(), &orderpb.ListUserOrdersRequest{
		UserId: userID.String(),
		Pagination: &commonpb.PaginationRequest{
			Offset: int32(offset),
			Limit:  int32(limit),
		},
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// ConfirmOrder handles POST /api/v1/orders/{id}/confirm.
func (p *ServiceProxy) ConfirmOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing order ID")
		return
	}

	resp, err := p.orderClient.ConfirmOrder(r.Context(), &orderpb.ConfirmOrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// CancelOrder handles POST /api/v1/orders/{id}/cancel.
func (p *ServiceProxy) CancelOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing order ID")
		return
	}

	resp, err := p.orderClient.CancelOrder(r.Context(), &orderpb.CancelOrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetPayment handles GET /api/v1/payments/{id}.
func (p *ServiceProxy) GetPayment(w http.ResponseWriter, r *http.Request) {
	paymentID := r.PathValue("id")
	if paymentID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing payment ID")
		return
	}

	resp, err := p.paymentClient.GetPayment(r.Context(), &paymentpb.GetPaymentRequest{
		PaymentId: paymentID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetPaymentByOrder handles GET /api/v1/payments/order/{id}.
func (p *ServiceProxy) GetPaymentByOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing order ID")
		return
	}

	resp, err := p.paymentClient.GetPaymentByOrder(r.Context(), &paymentpb.GetPaymentByOrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// writeJSON encodes v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Best effort; headers already sent.
		_ = err
	}
}

// writeGRPCError maps gRPC status codes to HTTP status codes.
func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpStatus := grpcToHTTPStatus(st.Code())
	writeJSONError(w, httpStatus, st.Message())
}

func grpcToHTTPStatus(code codes.Code) int {
	switch code {
	case codes.OK:
		return http.StatusOK
	case codes.NotFound:
		return http.StatusNotFound
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
