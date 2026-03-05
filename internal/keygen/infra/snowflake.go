package infra

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"
)

// Custom epoch: 2024-01-01 00:00:00 UTC
var epoch = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()

// Snowflake generates unique IDs using a Snowflake-inspired algorithm.
// Format: {prefix}_{timestamp_base36}_{nodeID}_{sequence}
type Snowflake struct {
	mu       sync.Mutex
	nodeID   uint16
	sequence uint16
	lastMS   int64
}

func NewSnowflake(nodeID uint16) *Snowflake {
	return &Snowflake{nodeID: nodeID}
}

func (s *Snowflake) Generate(_ context.Context, prefix string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli() - epoch

	if now == s.lastMS {
		s.sequence++
		if s.sequence > 4095 {
			// Wait for next millisecond
			for now <= s.lastMS {
				now = time.Now().UnixMilli() - epoch
			}
			s.sequence = 0
		}
	} else {
		s.sequence = 0
	}

	s.lastMS = now

	id := fmt.Sprintf("%s_%s_%d_%s",
		prefix,
		strconv.FormatInt(now, 36),
		s.nodeID,
		strconv.FormatUint(uint64(s.sequence), 36),
	)

	return id, nil
}

func (s *Snowflake) GenerateBatch(ctx context.Context, prefix string, count int) ([]string, error) {
	if count <= 0 {
		return nil, fmt.Errorf("snowflake.GenerateBatch: count must be positive, got %d", count)
	}
	if count > 1000 {
		return nil, fmt.Errorf("snowflake.GenerateBatch: count exceeds max 1000, got %d", count)
	}

	ids := make([]string, 0, count)
	for range count {
		id, err := s.Generate(ctx, prefix)
		if err != nil {
			return nil, fmt.Errorf("snowflake.GenerateBatch: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
