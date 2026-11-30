package httpx

import (
	"errors"
	"net/http"
)

// Error represents a structured HTTP error response.
type Error struct {
	Status  int
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string {
	return e.Message
}

// NewRequestError constructs an Error with an HTTP status code and message.
func NewRequestError(status int, message string) error {
	return &Error{Status: status, Message: message}
}

// NewValidationError constructs a 400 Bad Request Error with field-level details.
func NewValidationError(fields map[string]string) error {
	return &Error{
		Status:  http.StatusBadRequest,
		Message: "validation failed",
		Fields:  fields,
	}
}

// IsRequestError unwraps err into *Error if present.
func IsRequestError(err error) (*Error, bool) {
	var re *Error
	if errors.As(err, &re) {
		return re, true
	}
	return nil, false
}

// FieldError describes a single validation error on a request field.
type FieldError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

// ErrorResponse is the standard JSON envelope for API error responses.
type ErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// ShutdownError signals that the application should initiate a graceful shutdown.
type ShutdownError struct {
	Message string
}

func (se *ShutdownError) Error() string {
	return se.Message
}

// NewShutdownError constructs a ShutdownError.
func NewShutdownError(message string) error {
	return &ShutdownError{Message: message}
}

// IsShutdown reports whether err is a ShutdownError.
func IsShutdown(err error) bool {
	var se *ShutdownError
	return errors.As(err, &se)
}
