package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// ErrUserDoesNotExist is returned when a user cannot be found in the database.
var ErrUserDoesNotExist = connect.NewError(connect.CodeInternal, errors.New("user does not exist"))

// PBResponse converts a database user to its protobuf response format.
func PBResponse(user db.User) *timesensev1.User {
	return &timesensev1.User{
		Id:    user.ID,
		Email: user.Email,
	}
}

// GetCachedUserService retrieves a user by ID using Redis cache for lazy loading.
func (h *Handler) GetCachedUserService(ctx context.Context, id int64) (*db.User, error) {
	data := &db.User{}
	key := fmt.Sprintf("users:%d", id)
	loader := func() (any, error) {
		return h.store.GetUserById(ctx, id)
	}

	if err := utils.LazyLoad(ctx, h.cache, key, &data, loader); err != nil {
		return nil, err
	}

	return data, nil
}

// GetUserService handles the GetUser RPC request.
// It retrieves a single user by their ID.
func (h *Handler) GetUserService(ctx context.Context, req *timesensev1.GetUserRequest) (*timesensev1.GetUserResponse, error) {
	user, err := h.GetCachedUserService(ctx, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	return &timesensev1.GetUserResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data: &timesensev1.User{
			Id:    user.ID,
			Email: user.Email,
		},
	}, nil
}
