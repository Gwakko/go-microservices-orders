package infra

import (
	"context"
	"sync"
	"testing"
)

func TestGenerate_ReturnsNonEmptyWithPrefix(t *testing.T) {
	sf := NewSnowflake(1)
	id, err := sf.Generate(context.Background(), "ord")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty ID")
	}
	if len(id) < 4 || id[:4] != "ord_" {
		t.Fatalf("expected ID to start with 'ord_', got %q", id)
	}
}

func TestGenerate_UniqueIDs(t *testing.T) {
	sf := NewSnowflake(1)
	seen := make(map[string]bool, 1000)
	for range 1000 {
		id, err := sf.Generate(context.Background(), "key")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if seen[id] {
			t.Fatalf("duplicate ID: %s", id)
		}
		seen[id] = true
	}
}

func TestGenerateBatch_CorrectCount(t *testing.T) {
	tests := []struct {
		name  string
		count int
	}{
		{"one", 1},
		{"ten", 10},
		{"max", 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sf := NewSnowflake(1)
			ids, err := sf.GenerateBatch(context.Background(), "bat", tt.count)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(ids) != tt.count {
				t.Fatalf("expected %d IDs, got %d", tt.count, len(ids))
			}
		})
	}
}

func TestGenerateBatch_RejectsInvalidCount(t *testing.T) {
	tests := []struct {
		name  string
		count int
	}{
		{"zero", 0},
		{"negative", -1},
		{"over_max", 1001},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sf := NewSnowflake(1)
			_, err := sf.GenerateBatch(context.Background(), "bat", tt.count)
			if err == nil {
				t.Fatal("expected error for invalid count")
			}
		})
	}
}

func TestGenerate_ConcurrentUniqueness(t *testing.T) {
	sf := NewSnowflake(1)
	const goroutines = 10
	const perGoroutine = 100

	results := make([][]string, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := range goroutines {
		go func(idx int) {
			defer wg.Done()
			ids := make([]string, 0, perGoroutine)
			for range perGoroutine {
				id, err := sf.Generate(context.Background(), "con")
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				ids = append(ids, id)
			}
			results[idx] = ids
		}(g)
	}

	wg.Wait()

	seen := make(map[string]bool, goroutines*perGoroutine)
	for _, ids := range results {
		for _, id := range ids {
			if seen[id] {
				t.Fatalf("duplicate concurrent ID: %s", id)
			}
			seen[id] = true
		}
	}
}
