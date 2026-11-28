// pkg/user_error/user_error.go
package user_error

// UserNotFoundError represents an error when a user is not found.
type UserNotFoundError struct {
	message string
	cause   error
	enableSuppression bool
	writableStackTrace bool
}

// NewUserNotFoundError creates a new UserNotFoundError with an optional message and cause.
func NewUserNotFoundError(message string) *UserNotFoundError {
	return &UserNotFoundError{
		message: message,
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
