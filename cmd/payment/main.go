package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/gwakko/go-microservices-orders/internal/payment/api"
	"github.com/gwakko/go-microservices-orders/internal/payment/app"
	"github.com/gwakko/go-microservices-orders/internal/payment/infra"
	"github.com/gwakko/go-microservices-orders/pkg/middleware"
	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	httpPort := getEnv("PAYMENT_HTTP_PORT", "8082")
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/payments?sslmode=disable")
	natsURL := getEnv("NATS_URL", nats.DefaultURL)
	keygenAddr := getEnv("KEYGEN_GRPC_ADDR", "localhost:9084")
	failureRate := getEnvInt("GATEWAY_FAILURE_RATE", 10)

	// Connect to PostgreSQL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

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

	// Connect to keygen gRPC
	keygenConn, err := grpc.NewClient(keygenAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("failed to connect to keygen", "error", err)
		os.Exit(1)
	}
	defer keygenConn.Close()

	keygenClient := keygenpb.NewKeyGenServiceClient(keygenConn)

	// Wire dependencies
	repo := infra.NewPostgresPaymentRepository(db)
	mockGateway := infra.NewMockGateway(failureRate)
	cbGateway := infra.NewCircuitBreakerGateway(mockGateway)
	publisher := infra.NewNATSPublisher(js)
	subscriber := infra.NewNATSSubscriber(js)

	useCase := app.NewProcessPaymentUseCase(repo, cbGateway, publisher, keygenClient)
	handler := api.NewHandler(repo)

	// Start context with signal handling
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Subscribe to orders.created
	if err := subscriber.Subscribe(ctx, "ORDERS", "orders.created", "payment-service", useCase.HandleOrderCreated); err != nil {
		slog.Error("failed to subscribe to orders.created", "error", err)
		os.Exit(1)
	}

	// Setup HTTP server
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.Recovery(h)
	h = middleware.RequestID(h)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", httpPort),
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("payment service starting", "port", httpPort, "failure_rate", failureRate)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down payment service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	slog.Info("payment service stopped")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
