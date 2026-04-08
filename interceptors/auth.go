package interceptors

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const AuthHeaderKey = "Authorization"
const AuthType = "Bearer"
const AuthKey = "Claims"

func NewAuthInterceptor(tokenMaker *utils.TokenMaker, public map[string]bool) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if public[req.Spec().Procedure] {
				return next(ctx, req)
			}

			authHeader := req.Header().Get(AuthHeaderKey)
			if authHeader == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing authorization token"))
			}

			if !strings.HasPrefix(authHeader, AuthType) {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid authorization format"))
			}

			token := strings.TrimPrefix(authHeader, AuthType+" ")
			payload, err := tokenMaker.Validate(token)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}

			ctx = context.WithValue(ctx, AuthKey, payload)
			return next(ctx, req)
		}
	}
}

func PayloadFromContext(ctx context.Context, store db.Store, cache *redis.Client) (*db.User, error) {
	payload, ok := ctx.Value(AuthKey).(*utils.TokenPayload)
	if !ok {
		return nil, status.Error(
			codes.Unauthenticated,
			"you are not authorized",
		)
	}

	user := &db.User{}
	key := fmt.Sprintf("users:%s", payload.Email)
	loader := func() (any, error) {
		return store.GetUserByEmail(ctx, payload.Email)
	}

	if err := utils.LazyLoad(ctx, cache, key, &user, loader); err != nil {
		return nil, err
	}

	return user, nil
}
