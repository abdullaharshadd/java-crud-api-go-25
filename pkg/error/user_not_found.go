// pkg/error/user_not_found.go
package error

import (
	"fmt"
	"errors"
)

// UserNotFoundErr represents an error when a user is not found.
var UserNotFoundErr = errors.New("user not found")

// NewUserNotFoundError creates a new UserNotFoundError with an optional message.
func NewUserNotFoundError(message string) error {
	if message == "" {
		return UserNotFoundErr
	}
	return fmt.Errorf("%s: %w", message, UserNotFoundErr)
}