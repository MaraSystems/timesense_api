package users

import (
	"context"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrUserAlreadyExists = status.Errorf(codes.AlreadyExists, "user with the given email already exists")

func (h *Handler) CreateUserService(ctx context.Context, req *timesensev1.CreateUserRequest) (*timesensev1.CreateUserResponse, error) {
	existingUser, err := h.store.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, ErrUserAlreadyExists
	}

	user, err := h.store.CreateUser(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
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
