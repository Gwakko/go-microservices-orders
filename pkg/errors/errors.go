package errors

import (
	stderrors "errors"
	"fmt"
)

// DomainError represents a structured business error with a code.
type DomainError struct {
	Code    string
	Message string
	Err     error
}

func New(code, message string) *DomainError {
	return &DomainError{Code: code, Message: message}
}

func Wrap(code, message string, err error) *DomainError {
	return &DomainError{Code: code, Message: message, Err: err}
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error { return e.Err }

func (e *DomainError) Is(target error) bool {
	t, ok := target.(*DomainError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Sentinel errors.
var (
	ErrNotFound     = New(CodeNotFound, "resource not found")
	ErrConflict     = New(CodeConflict, "resource already exists")
	ErrValidation   = New(CodeValidation, "validation failed")
	ErrUnauthorized = New(CodeUnauthorized, "unauthorized")
	ErrForbidden    = New(CodeForbidden, "forbidden")
	ErrInternal     = New(CodeInternal, "internal error")
	ErrTimeout      = New(CodeTimeout, "operation timed out")
	ErrUnavailable  = New(CodeUnavailable, "service unavailable")
)

// Is delegates to standard library errors.Is.
func Is(err, target error) bool { return stderrors.Is(err, target) }

// As delegates to standard library errors.As.
func As(err error, target any) bool { return stderrors.As(err, target) }
