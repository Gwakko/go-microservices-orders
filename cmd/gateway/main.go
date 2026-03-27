package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/gwakko/go-microservices-orders/internal/gateway"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := gateway.LoadConfig()

	// Connect to Redis.
	redisOpts, err := redis.ParseURL(fmt.Sprintf("redis://%s", cfg.RedisURL))
	if err != nil {
		// Fall back to simple address.
		redisOpts = &redis.Options{Addr: cfg.RedisURL}
	}
	redisClient := redis.NewClient(redisOpts)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		slog.Warn("redis ping failed, rate limiting will fail open", "error", err)
	}

	// Dial gRPC connections.
	orderConn, err := dialGRPC(ctx, cfg.OrderGRPCAddr)
	if err != nil {
		slog.Error("failed to connect to order service", "error", err, "addr", cfg.OrderGRPCAddr)
		os.Exit(1)
	}

	paymentConn, err := dialGRPC(ctx, cfg.PaymentGRPCAddr)
	if err != nil {
		slog.Error("failed to connect to payment service", "error", err, "addr", cfg.PaymentGRPCAddr)
		os.Exit(1)
	}

	keygenConn, err := dialGRPC(ctx, cfg.KeygenGRPCAddr)
	if err != nil {
		slog.Error("failed to connect to keygen service", "error", err, "addr", cfg.KeygenGRPCAddr)
		os.Exit(1)
	}

	// Build gateway.
	gw := gateway.New(cfg, redisClient, orderConn, paymentConn, keygenConn)
	defer gw.Close()

	handler := gw.NewRouter()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.HTTPPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		slog.Info("gateway starting", "port", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down gateway...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	slog.Info("gateway stopped")
}

func dialGRPC(ctx context.Context, addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial grpc %s: %w", addr, err)
	}
	return conn, nil
}
