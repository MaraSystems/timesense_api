package users

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// ErrUserAlreadyExists is returned when attempting to create a user with an email that already exists.
var ErrUserAlreadyExists = connect.NewError(connect.CodeAlreadyExists, errors.New("user with the given email already exists"))

// CreateUserService handles the CreateUser RPC request.
// It creates a new user with hashed password after checking for duplicate email.
func (h *Handler) CreateUserService(ctx context.Context, req *timesensev1.CreateUserRequest) (*timesensev1.CreateUserResponse, error) {
	existingUser, err := h.store.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.InternalError(err)
	}

	arg := db.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hashedPassword,
	}

	user, err := h.store.CreateUser(ctx, arg)
	if err != nil {
		return nil, utils.InternalError(err)
	}

	return &timesensev1.CreateUserResponse{
		Success: true,
		Message: "User created successfully",
		Data: &timesensev1.User{
			Id:    user.ID,
			Email: user.Email,
		},
	}, nil
}
