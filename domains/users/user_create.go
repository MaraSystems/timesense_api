package users

import (
	"context"

	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrUserAlreadyExists = status.Errorf(codes.AlreadyExists, "user with the given email already exists")

func (h *Handler) CreateUserService(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	existingUser, err := h.store.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, ErrUserAlreadyExists
	}

	user, err := h.store.CreateUser(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.CreateUserResponse{
		Success: true,
		Message: "User created successfully",
		Data: &pb.User{
			Id:    user.ID,
			Email: user.Email,
		},
	}, nil
}
