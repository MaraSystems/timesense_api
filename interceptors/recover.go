package interceptors

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
)

// NewRecoverInterceptor creates a new panic recovery interceptor for ConnectRPC.
// It catches panics in request handlers and converts them to internal errors
// to prevent the server from crashing.
func NewRecoverInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (res connect.AnyResponse, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = connect.NewError(connect.CodeInternal, fmt.Errorf("panic: %v", r))
				}
			}()
			return next(ctx, req)
		}
	}
}