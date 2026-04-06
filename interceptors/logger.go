package interceptors

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func LoggerInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	res, err := handler(ctx, req)

	duration := time.Since(start)
	code := codes.OK
	if err != nil {
		code = status.Code(err)
		log.Printf("gRPC request - method: %s. duration: %d. code: %d. status: %s.", info.FullMethod, duration, code, err.Error())
		return res, err
	}

	log.Printf("gRPC request - method: %s. duration: %d. code: %d. status: %s.", info.FullMethod, duration, code, code.String())
	return res, err
}
