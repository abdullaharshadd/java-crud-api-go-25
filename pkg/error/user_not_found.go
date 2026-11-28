package error

import (
	"errors"
)

// UserNotFoundError represents an error when a user is not found.
type UserNotFoundError struct {
	message string
	cause   error
	enableSuppression bool
	writableStackTrace bool
}

// NewUserNotFoundError creates a new UserNotFoundError with an optional message and cause.
func NewUserNotFoundError(message string, cause error, enableSuppression bool, writableStackTrace bool) *UserNotFoundError {
	return &UserNotFoundError{
		message: message,
		cause: cause,
	enableSuppression: enableSuppression,
	writableStackTrace: writableStackTrace,
	}
}

// Error returns the error message.
func (e *UserNotFoundError) Error() string {
	if e.message != "" {
		return e.message
	}
	return "user not found"
}

// Unwrap returns the underlying cause.
func (e *UserNotFoundError) Unwrap() error {
	return e.cause
}
