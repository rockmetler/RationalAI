package engine

import "fmt"

// AppError represents an error in the RationalAI system
type AppError struct {
	Code    string // e.g., "INVALID_REQUEST", "PATTERN_NOT_FOUND"
	Message string
	Err     error // underlying error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Error constructors
func ErrInvalidRequest(msg string) *AppError {
	return &AppError{Code: "INVALID_REQUEST", Message: msg}
}

func ErrNotFound(resource string) *AppError {
	return &AppError{Code: "NOT_FOUND", Message: fmt.Sprintf("%s not found", resource)}
}

func ErrConflict(msg string) *AppError {
	return &AppError{Code: "CONFLICT", Message: msg}
}

func ErrInternal(msg string, err error) *AppError {
	return &AppError{Code: "INTERNAL_ERROR", Message: msg, Err: err}
}

func ErrConstraintViolation(constraint string) *AppError {
	return &AppError{Code: "CONSTRAINT_VIOLATION", Message: fmt.Sprintf("Constraint violated: %s", constraint)}
}
