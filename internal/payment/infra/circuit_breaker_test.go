package infra

import (
	"testing"
	"time"
)

func TestBreaker_StartsClosed(t *testing.T) {
	b := NewBreaker(3, 2, 100*time.Millisecond)
	if !b.Allow() {
		t.Fatal("new breaker should allow requests (closed state)")
	}
}

func TestBreaker_OpensAfterThresholdFailures(t *testing.T) {
	b := NewBreaker(3, 2, 100*time.Millisecond)

	for range 3 {
		b.RecordFailure()
	}

	if b.Allow() {
		t.Fatal("breaker should reject requests after reaching failure threshold")
	}
}

func TestBreaker_RejectsWhenOpen(t *testing.T) {
	b := NewBreaker(1, 1, 1*time.Hour)
	b.RecordFailure() // opens

	if b.Allow() {
		t.Fatal("open breaker should reject requests")
	}
}

func TestBreaker_TransitionsToHalfOpenAfterTimeout(t *testing.T) {
	b := NewBreaker(1, 2, 10*time.Millisecond)
	b.RecordFailure() // opens

	if b.Allow() {
		t.Fatal("should be open immediately after failure")
	}

	time.Sleep(15 * time.Millisecond)

	if !b.Allow() {
		t.Fatal("breaker should transition to half-open after timeout and allow request")
	}
}

func TestBreaker_ClosesAfterSuccessThresholdInHalfOpen(t *testing.T) {
	b := NewBreaker(1, 2, 10*time.Millisecond)
	b.RecordFailure() // opens

	time.Sleep(15 * time.Millisecond)
	b.Allow() // transitions to half-open

	b.RecordSuccess()
	b.RecordSuccess()

	// Should now be closed; verify by recording failures without opening
	if !b.Allow() {
		t.Fatal("breaker should be closed after success threshold in half-open")
	}
}

func TestBreaker_ReopensOnFailureInHalfOpen(t *testing.T) {
	b := NewBreaker(1, 2, 10*time.Millisecond)
	b.RecordFailure() // opens

	time.Sleep(15 * time.Millisecond)
	b.Allow() // transitions to half-open

	b.RecordFailure() // should re-open

	if b.Allow() {
		t.Fatal("breaker should re-open on failure in half-open state")
	}
}
