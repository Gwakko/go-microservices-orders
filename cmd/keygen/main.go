package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"github.com/gwakko/go-microservices-orders/internal/keygen/infra"
	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

func main() {
	port := getEnv("KEYGEN_GRPC_PORT", "9084")
	nodeID := getEnvInt("KEYGEN_NODE_ID", 1)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	generator := infra.NewSnowflake(uint16(nodeID))
	grpcServer := infra.NewGRPCServer(generator)

	server := grpc.NewServer()
	keygenpb.RegisterKeyGenServiceServer(server, grpcServer)

	healthSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthSrv)
	healthSrv.SetServingStatus("keygen.v1.KeyGenService", grpc_health_v1.HealthCheckResponse_SERVING)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		slog.Error("failed to listen", "error", err, "port", port)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		slog.Info("keygen service starting", "port", port, "node_id", nodeID)
		if err := server.Serve(lis); err != nil {
			slog.Error("grpc server error", "error", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down keygen service...")
	server.GracefulStop()
	slog.Info("keygen service stopped")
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
