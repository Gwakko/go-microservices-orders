package gateway

import "os"

// Config holds all configuration for the API Gateway.
type Config struct {
	HTTPPort        string
	OrderGRPCAddr   string
	PaymentGRPCAddr string
	KeygenGRPCAddr  string
	NotificationURL string
	RedisURL        string
	JWTSecret       string
}

// LoadConfig reads configuration from environment variables with sensible defaults.
func LoadConfig() *Config {
	return &Config{
		HTTPPort:        getEnv("GATEWAY_HTTP_PORT", "8080"),
		OrderGRPCAddr:   getEnv("ORDER_GRPC_ADDR", "localhost:9081"),
		PaymentGRPCAddr: getEnv("PAYMENT_GRPC_ADDR", "localhost:9082"),
		KeygenGRPCAddr:  getEnv("KEYGEN_GRPC_ADDR", "localhost:9084"),
		NotificationURL: getEnv("NOTIFICATION_URL", "http://localhost:8085"),
		RedisURL:        getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-in-production"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
