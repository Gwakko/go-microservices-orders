package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// HealthChecker aggregates health status from all backend services.
type HealthChecker struct {
	orderConn   *grpc.ClientConn
	paymentConn *grpc.ClientConn
	keygenConn  *grpc.ClientConn
	notifURL    string
}

// NewHealthChecker creates a HealthChecker with connections to all backend services.
func NewHealthChecker(orderConn, paymentConn, keygenConn *grpc.ClientConn, notifURL string) *HealthChecker {
	return &HealthChecker{
		orderConn:   orderConn,
		paymentConn: paymentConn,
		keygenConn:  keygenConn,
		notifURL:    notifURL,
	}
}

type healthResponse struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}

// ServeHTTP handles GET /healthz.
func (hc *HealthChecker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	services := map[string]string{}
	mu := sync.Mutex{}
	wg := sync.WaitGroup{}

	// Check gRPC services.
	grpcChecks := []struct {
		name string
		conn *grpc.ClientConn
	}{
		{"order", hc.orderConn},
		{"payment", hc.paymentConn},
		{"keygen", hc.keygenConn},
	}

	for _, svc := range grpcChecks {
		wg.Add(1)
		go func(name string, conn *grpc.ClientConn) {
			defer wg.Done()
			st := checkGRPCHealth(ctx, conn)
			mu.Lock()
			services[name] = st
			mu.Unlock()
		}(svc.name, svc.conn)
	}

	// Check notification service via HTTP.
	wg.Add(1)
	go func() {
		defer wg.Done()
		st := checkHTTPHealth(ctx, hc.notifURL)
		mu.Lock()
		services["notification"] = st
		mu.Unlock()
	}()

	wg.Wait()

	overall := "healthy"
	for _, st := range services {
		if st != "healthy" {
			overall = "degraded"
			break
		}
	}

	resp := healthResponse{
		Status:   overall,
		Services: services,
	}

	w.Header().Set("Content-Type", "application/json")
	if overall != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func checkGRPCHealth(ctx context.Context, conn *grpc.ClientConn) string {
	if conn == nil {
		return "unhealthy"
	}

	client := grpc_health_v1.NewHealthClient(conn)
	resp, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		return fmt.Sprintf("unhealthy: %v", err)
	}
	if resp.GetStatus() == grpc_health_v1.HealthCheckResponse_SERVING {
		return "healthy"
	}
	return fmt.Sprintf("unhealthy: %s", resp.GetStatus().String())
}

func checkHTTPHealth(ctx context.Context, baseURL string) string {
	if baseURL == "" {
		return "unhealthy: no URL configured"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
	if err != nil {
		return fmt.Sprintf("unhealthy: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Sprintf("unhealthy: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "healthy"
	}
	return fmt.Sprintf("unhealthy: status %d", resp.StatusCode)
}
