package utils

import (
	"fmt"

	"connectrpc.com/connect"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func NewResponse(message string, data interface{}) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func InternalError(err error) error {
	return connect.NewError(connect.CodeInternal, fmt.Errorf("internal server error: %s", err))
}
