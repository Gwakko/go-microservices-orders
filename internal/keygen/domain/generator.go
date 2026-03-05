package domain

import "context"

// Generator produces globally unique identifiers.
type Generator interface {
	Generate(ctx context.Context, prefix string) (string, error)
	GenerateBatch(ctx context.Context, prefix string, count int) ([]string, error)
}
