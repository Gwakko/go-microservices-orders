package infra

import (
	"context"
	"fmt"

	"github.com/gwakko/go-microservices-orders/internal/keygen/domain"
	keygenpb "github.com/gwakko/go-microservices-orders/proto/keygen/v1"
)

type GRPCServer struct {
	keygenpb.UnimplementedKeyGenServiceServer
	generator domain.Generator
}

func NewGRPCServer(generator domain.Generator) *GRPCServer {
	return &GRPCServer{generator: generator}
}

func (s *GRPCServer) GenerateID(ctx context.Context, req *keygenpb.GenerateIDRequest) (*keygenpb.GenerateIDResponse, error) {
	id, err := s.generator.Generate(ctx, req.GetPrefix())
	if err != nil {
		return nil, fmt.Errorf("grpc.GenerateID: %w", err)
	}
	return &keygenpb.GenerateIDResponse{Id: id}, nil
}

func (s *GRPCServer) GenerateBatch(ctx context.Context, req *keygenpb.GenerateBatchRequest) (*keygenpb.GenerateBatchResponse, error) {
	ids, err := s.generator.GenerateBatch(ctx, req.GetPrefix(), int(req.GetCount()))
	if err != nil {
		return nil, fmt.Errorf("grpc.GenerateBatch: %w", err)
	}
	return &keygenpb.GenerateBatchResponse{Ids: ids}, nil
}
