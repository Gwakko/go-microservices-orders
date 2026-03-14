package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/gwakko/go-microservices-orders/internal/order/api"
	"github.com/gwakko/go-microservices-orders/internal/order/app"
	"github.com/gwakko/go-microservices-orders/internal/order/infra"
	"github.com/gwakko/go-microservices-orders/internal/order/outbox"
	"github.com/gwakko/go-microservices-orders/pkg/events"
	"github.com/gwakko/go-microservices-orders/pkg/middleware"
	"github.com/gwakko/go-microservices-orders/pkg/types"
	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	httpPort := getEnv("ORDER_HTTP_PORT", "8081")
	dbURL := getEnv("ORDER_DB_URL", "postgres://postgres:postgres@localhost:5432/orders_db?sslmode=disable")
	natsURL := getEnv("NATS_URL", "nats://localhost:4222")
	keygenAddr := getEnv("KEYGEN_ADDR", "localhost:9084")

	// Connect to PostgreSQL.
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
	slog.Info("connected to PostgreSQL")

	// Connect to NATS.
	nc, err := nats.Connect(natsURL)
	if err != nil {
		slog.Error("failed to connect to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		slog.Error("failed to create JetStream context", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to NATS JetStream")

	// Ensure the ORDERS stream exists.
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     "ORDERS",
		Subjects: []string{"orders.>"},
	})
	if err != nil {
		slog.Error("failed to create ORDERS stream", "error", err)
		os.Exit(1)
	}

	// Connect to KeyGen gRPC service.
	keygenConn, err := grpc.NewClient(keygenAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("failed to connect to keygen service", "error", err)
		os.Exit(1)
	}
	defer keygenConn.Close()
	slog.Info("connected to KeyGen gRPC", "addr", keygenAddr)

	// Wire dependencies.
	repo := infra.NewPostgresRepository(db)
	publisher := infra.NewNATSPublisher(js)
	keygenClient := infra.NewKeygenClient(keygenpb.NewKeyGenServiceClient(keygenConn))

	createUC := app.NewCreateOrderUseCase(repo, publisher, keygenClient)
	confirmUC := app.NewConfirmOrderUseCase(repo, publisher)
	cancelUC := app.NewCancelOrderUseCase(repo, publisher)
	paymentUC := app.NewHandlePaymentResultUseCase(repo, publisher)

	handler := api.NewHandler(createUC, confirmUC, cancelUC, repo)

	// Set up HTTP router and middleware.
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	var httpHandler http.Handler = mux
	httpHandler = middleware.Logging(httpHandler)
	httpHandler = middleware.RequestID(httpHandler)
	httpHandler = middleware.Recovery(httpHandler)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", httpPort),
		Handler: httpHandler,
	}

	// Context for graceful shutdown.
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Start outbox relay.
	relay := outbox.NewRelay(db, publisher, 2*time.Second, 50)
	relay.Start(ctx)

	// Subscribe to payment result events.
	go subscribePaymentResults(ctx, js, paymentUC)

	// Start HTTP server.
	go func() {
		slog.Info("order service starting", "port", httpPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down order service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	slog.Info("order service stopped")
}

// subscribePaymentResults subscribes to payment completion and failure events from NATS.
func subscribePaymentResults(ctx context.Context, js nats.JetStreamContext, uc *app.HandlePaymentResultUseCase) {
	// Ensure the PAYMENTS stream exists for subscribing.
	_, err := js.AddStream(&nats.StreamConfig{
		Name:     "PAYMENTS",
		Subjects: []string{"payment.>"},
	})
	if err != nil {
		slog.Error("failed to ensure PAYMENTS stream", "error", err)
		return
	}

	sub, err := js.Subscribe("payment.>", func(msg *nats.Msg) {
		var envelope events.Envelope
		if err := json.Unmarshal(msg.Data, &envelope); err != nil {
			slog.Error("payment subscriber: unmarshal envelope", "error", err)
			_ = msg.Nak()
			return
		}

		var result app.PaymentResult
		switch envelope.Type {
		case app.EventPaymentCompleted:
			var data struct {
				OrderID string `json:"order_id"`
			}
			if err := json.Unmarshal(envelope.Data, &data); err != nil {
				slog.Error("payment subscriber: unmarshal data", "error", err)
				_ = msg.Nak()
				return
			}
			result = app.PaymentResult{
				OrderID: types.OrderID(data.OrderID),
				Success: true,
			}
		case app.EventPaymentFailed:
			var data struct {
				OrderID string `json:"order_id"`
				Reason  string `json:"reason"`
			}
			if err := json.Unmarshal(envelope.Data, &data); err != nil {
				slog.Error("payment subscriber: unmarshal data", "error", err)
				_ = msg.Nak()
				return
			}
			result = app.PaymentResult{
				OrderID: types.OrderID(data.OrderID),
				Success: false,
				Reason:  data.Reason,
			}
		default:
			_ = msg.Ack()
			return
		}

		if err := uc.Execute(ctx, result); err != nil {
			slog.Error("payment subscriber: handle result", "error", err, "order_id", result.OrderID)
			_ = msg.Nak()
			return
		}

		_ = msg.Ack()
		slog.Info("payment result processed", "order_id", result.OrderID, "success", result.Success)
	}, nats.Durable("order-payment-consumer"), nats.DeliverAll())

	if err != nil {
		slog.Error("failed to subscribe to payment events", "error", err)
		return
	}

	slog.Info("subscribed to payment events")

	<-ctx.Done()
	_ = sub.Unsubscribe()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
