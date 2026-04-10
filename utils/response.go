package utils

import (
	"fmt"

	"connectrpc.com/connect"
)

// Response represents a standard API response structure.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// NewResponse creates a successful response with the given message and data.
func NewResponse(message string, data interface{}) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// InternalError creates a ConnectRPC internal error wrapping the provided error.
func InternalError(err error) error {
	return connect.NewError(connect.CodeInternal, fmt.Errorf("internal server error: %s", err))
}
