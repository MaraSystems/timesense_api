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
)

const AuthHeaderKey = "Authorization"
const AuthType = "Bearer"
const AuthKey = "Claims"

var ErrUnAuthenticated = errors.New("you are not authenticated")

// NewAuthInterceptor creates a new authentication interceptor for ConnectRPC.
// It validates JWT tokens from the Authorization header and loads user information
// from cache or database. Public routes bypass authentication entirely.
func NewAuthInterceptor(tokenMaker *utils.TokenMaker, store db.Store, cache *redis.Client, public map[string]bool) connect.UnaryInterceptorFunc {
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

			user, err := GetCachedUser(ctx, store, cache, payload.Email)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}

			ctx = context.WithValue(ctx, AuthKey, user)
			return next(ctx, req)
		}
	}
}

// GetCachedUser retrieves a user by email from cache or database.
// It uses lazy loading to cache the user data on first access.
func GetCachedUser(ctx context.Context, store db.Store, cache *redis.Client, email string) (*db.User, error) {
	user := &db.User{}
	key := fmt.Sprintf("users:%s", email)
	loader := func() (any, error) {
		return store.GetUserByEmail(ctx, email)
	}

	if err := utils.LazyLoad(ctx, cache, key, &user, loader); err != nil {
		return nil, ErrUnAuthenticated
	}

	return user, nil
}