package gateway

import (
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	orderpb "github.com/gwakko/go-microservices-orders/proto/order/v1"
	paymentpb "github.com/gwakko/go-microservices-orders/proto/payment/v1"
)

// Gateway holds all dependencies for the API gateway.
type Gateway struct {
	config        *Config
	proxy         *ServiceProxy
	health        *HealthChecker
	rateLimiter   *RateLimiter
	redisClient   *redis.Client
	orderConn     *grpc.ClientConn
	paymentConn   *grpc.ClientConn
	keygenConn    *grpc.ClientConn
}

// New creates a fully wired Gateway from the given dependencies.
func New(
	cfg *Config,
	redisClient *redis.Client,
	orderConn, paymentConn, keygenConn *grpc.ClientConn,
) *Gateway {
	orderClient := orderpb.NewOrderServiceClient(orderConn)
	paymentClient := paymentpb.NewPaymentServiceClient(paymentConn)

	return &Gateway{
		config:      cfg,
		proxy:       NewServiceProxy(orderClient, paymentClient),
		health:      NewHealthChecker(orderConn, paymentConn, keygenConn, cfg.NotificationURL),
		rateLimiter: NewRateLimiter(redisClient, 100, 10),
		redisClient: redisClient,
		orderConn:   orderConn,
		paymentConn: paymentConn,
		keygenConn:  keygenConn,
	}
}

// Close shuts down all connections.
func (g *Gateway) Close() {
	if g.orderConn != nil {
		g.orderConn.Close()
	}
	if g.paymentConn != nil {
		g.paymentConn.Close()
	}
	if g.keygenConn != nil {
		g.keygenConn.Close()
	}
	if g.redisClient != nil {
		g.redisClient.Close()
	}
}
