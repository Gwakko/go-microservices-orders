package errors

import (
	stderrors "errors"
	"testing"
)

func TestDomainError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *DomainError
		want string
	}{
		{
			name: "without wrapped error",
			err:  New("NOT_FOUND", "resource not found"),
			want: "NOT_FOUND: resource not found",
		},
		{
			name: "with wrapped error",
			err:  Wrap("INTERNAL", "db failed", stderrors.New("connection refused")),
			want: "INTERNAL: db failed: connection refused",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Fatalf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDomainError_Unwrap(t *testing.T) {
	inner := stderrors.New("inner")
	err := Wrap("CODE", "msg", inner)
	if err.Unwrap() != inner {
		t.Fatal("Unwrap() should return the wrapped error")
	}

	noWrap := New("CODE", "msg")
	if noWrap.Unwrap() != nil {
		t.Fatal("Unwrap() should return nil when no wrapped error")
	}
}

func TestDomainError_Is_WithSentinels(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{
			name:   "matching sentinel",
			err:    Wrap(CodeNotFound, "user not found", stderrors.New("sql: no rows")),
			target: ErrNotFound,
			want:   true,
		},
		{
			name:   "non-matching sentinel",
			err:    Wrap(CodeNotFound, "user not found", stderrors.New("sql: no rows")),
			target: ErrConflict,
			want:   false,
		},
		{
			name:   "same code different message",
			err:    New(CodeValidation, "field X invalid"),
			target: ErrValidation,
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Is(tt.err, tt.target); got != tt.want {
				t.Fatalf("Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWrap_PreservesCode(t *testing.T) {
	inner := stderrors.New("boom")
	err := Wrap(CodeTimeout, "operation failed", inner)

	if err.Code != CodeTimeout {
		t.Fatalf("expected code %q, got %q", CodeTimeout, err.Code)
	}

	if !Is(err, ErrTimeout) {
		t.Fatal("wrapped error should match ErrTimeout sentinel via Is()")
	}
}
