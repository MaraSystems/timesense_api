package interceptors

import (
	"context"
	"log"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NewLoggerInterceptor creates a new logging interceptor for ConnectRPC.
// It logs request method, endpoint, duration, and status code for each request.
func NewLoggerInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			res, err := next(ctx, req)

			duration := time.Since(start)
			code := codes.OK
			if err != nil {
				code = status.Code(err)
				log.Printf("gRPC request - method: %s. endpoint: %s. duration: %d. code: %d. status: %s.", req.HTTPMethod(), req.Spec().Procedure, duration, code, err.Error())
				return res, err
			}

			log.Printf("gRPC request - method: %s. endpoint: %s. duration: %d. code: %d. status: %s.", req.HTTPMethod(), req.Spec().Procedure, duration, code, code.String())
			return res, err
		}
	}
}