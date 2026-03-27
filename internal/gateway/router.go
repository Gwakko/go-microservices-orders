package gateway

import (
	"net/http"

	"github.com/gwakko/go-microservices-orders/pkg/middleware"
)

// NewRouter builds the HTTP handler with all middleware and routes.
func (g *Gateway) NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Health check (no auth, no rate limit).
	mux.Handle("GET /healthz", g.health)

	// Order routes.
	mux.HandleFunc("POST /api/v1/orders", g.proxy.CreateOrder)
	mux.HandleFunc("GET /api/v1/orders/{id}", g.proxy.GetOrder)
	mux.HandleFunc("GET /api/v1/orders", g.proxy.ListUserOrders)
	mux.HandleFunc("POST /api/v1/orders/{id}/confirm", g.proxy.ConfirmOrder)
	mux.HandleFunc("POST /api/v1/orders/{id}/cancel", g.proxy.CancelOrder)

	// Payment routes.
	mux.HandleFunc("GET /api/v1/payments/{id}", g.proxy.GetPayment)
	mux.HandleFunc("GET /api/v1/payments/order/{id}", g.proxy.GetPaymentByOrder)

	// Build middleware chain: Recovery -> RequestID -> Logging -> RateLimit -> Auth -> routes.
	var handler http.Handler = mux
	handler = g.AuthMiddleware(handler)
	handler = g.RateLimitMiddleware(handler)
	handler = middleware.Logging(handler)
	handler = middleware.RequestID(handler)
	handler = middleware.Recovery(handler)

	return handler
}
