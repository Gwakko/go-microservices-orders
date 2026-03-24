package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/gwakko/go-microservices-orders/internal/notification/domain"
	"github.com/gwakko/go-microservices-orders/internal/notification/infra"
	"github.com/gwakko/go-microservices-orders/pkg/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	httpPort := getEnv("NOTIFICATION_HTTP_PORT", "8083")
	natsURL := getEnv("NATS_URL", nats.DefaultURL)

	// Create hub
	hub := infra.NewHub()

	// Connect to NATS
	nc, err := nats.Connect(natsURL)
	if err != nil {
		slog.Error("failed to connect to nats", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		slog.Error("failed to create jetstream context", "error", err)
		os.Exit(1)
	}

	// Create notification channels
	channels := []domain.Channel{
		infra.NewEmailStub(),
		infra.NewPushStub(),
	}

	// Start context with signal handling
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Set up NATS subscribers
	subscriber := infra.NewNATSSubscriber(js, hub, channels)
	if err := subscriber.SubscribeAll(ctx); err != nil {
		slog.Error("failed to subscribe to events", "error", err)
		os.Exit(1)
	}

	// HTTP routes
	mux := http.NewServeMux()

	wsHandler := infra.NewWSHandler(hub)
	sseHandler := infra.NewSSEHandler(hub)

	mux.Handle("GET /ws", wsHandler)
	mux.Handle("GET /sse", sseHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"status":      "ok",
			"connections": hub.ConnectionCount(),
		})
	})

	// Apply middleware
	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.Recovery(h)
	h = middleware.RequestID(h)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", httpPort),
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // disabled for WebSocket/SSE long-lived connections
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("notification service starting", "port", httpPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down notification service...")

	// Close all hub connections
	hub.CloseAll()

	// Drain NATS connection
	if err := nc.Drain(); err != nil {
		slog.Error("nats drain error", "error", err)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	slog.Info("notification service stopped")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
