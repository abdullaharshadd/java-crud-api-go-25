// internal/smartcontact/error/rest_response_entity_exception_handling.go
package errors_custom

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"migrated-app/pkg/model"
	"errors"
)

// UserNotFoundException represents a custom exception for user not found scenarios.
type UserNotFoundException struct {
	error
}

// NewUserNotFoundException creates a new UserNotFoundException with an optional cause error.
func NewUserNotFoundException(msg string, cause error) *UserNotFoundException {
	return &UserNotFoundException{
		error: fmt.Errorf("%w: %s", cause, msg),
	}
}

// ErrorResponse handles exceptions and returns a structured error response.
func ErrorResponse(err error) (*http.Response, error) {
	var status int
	var message string
	
	if errors.As(err, &UserNotFoundException{}) {
		status = http.StatusNotFound
	} else {
		status = http.StatusInternalServerError
	}
	
	message = err.Error()
	errorMessage := model.NewErrorMessage(status, message)
	
	response := &http.Response{
		StatusCode: status,
		Body:       ioutil.NopCloser(bytes.NewBuffer([]byte(errorMessage.Message))),
	}
	
	return response, nil
}