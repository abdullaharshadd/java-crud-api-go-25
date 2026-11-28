// pkg/model/error_message.go
package model

// ErrorMessage represents an error message with a status and a message.
type ErrorMessage struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

// NewErrorMessage creates a new ErrorMessage instance.
func NewErrorMessage(status int, message string) *ErrorMessage {
	return &ErrorMessage{
		Status:  status,
		Message: message,
	}
}