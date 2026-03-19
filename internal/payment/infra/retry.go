package infra

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

// WithRetry executes fn with exponential backoff and jitter.
// Backoff formula: baseSleep * 2^attempt + jitter.
// Respects context cancellation between attempts.
func WithRetry(ctx context.Context, maxAttempts int, baseSleep time.Duration, fn func() error) error {
	var lastErr error
	for attempt := range maxAttempts {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Don't sleep after the last attempt
		if attempt == maxAttempts-1 {
			break
		}

		// Exponential backoff with jitter
		backoff := baseSleep * (1 << uint(attempt))
		jitter := time.Duration(rand.Int64N(int64(baseSleep)))
		sleep := backoff + jitter

		select {
		case <-time.After(sleep):
		case <-ctx.Done():
			return fmt.Errorf("retry: context cancelled after %d attempts: %w", attempt+1, ctx.Err())
		}
	}
	return fmt.Errorf("retry: exhausted %d attempts: %w", maxAttempts, lastErr)
}
