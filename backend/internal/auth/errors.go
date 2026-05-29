package auth

import "errors"

var (
	ErrAlreadyInitialized = errors.New("already initialized")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrSessionExpired       = errors.New("session expired")
	ErrValidation           = errors.New("validation failed")
)

// ValidationError carries field-level validation failures.
type ValidationError struct {
	Detail string
	Fields map[string]string
}

func (e *ValidationError) Error() string { return e.Detail }
