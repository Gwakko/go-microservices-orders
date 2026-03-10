package infra

import (
	"context"
	"fmt"

	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

// KeygenClient implements app.IDGenerator via gRPC.
type KeygenClient struct {
	client keygenpb.KeyGenServiceClient
}

// NewKeygenClient creates a new KeygenClient.
func NewKeygenClient(client keygenpb.KeyGenServiceClient) *KeygenClient {
	return &KeygenClient{client: client}
}

// Generate calls the KeyGen gRPC service to generate a unique ID with the given prefix.
func (c *KeygenClient) Generate(ctx context.Context, prefix string) (string, error) {
	resp, err := c.client.GenerateID(ctx, &keygenpb.GenerateIDRequest{
		Prefix: prefix,
	})
	if err != nil {
		return "", fmt.Errorf("keygen.Generate: %w", err)
	}
	return resp.GetId(), nil
}
