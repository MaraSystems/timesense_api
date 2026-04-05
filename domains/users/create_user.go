package users

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"github.com/MaraSystems/timesense/pb"
)

var ErrUserAlreadyExists = errors.New("user with the given email already exists")

func (h *Handler) CreateUserService(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	// validate the request
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, errors.New("invalid email address")
	}

	existingUser, err := h.store.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, ErrUserAlreadyExists
	}

	user, err := h.store.CreateUser(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	// The implementation of the CreateUser method will be added in the next steps.
	return &pb.CreateUserResponse{
		Success: true,
		Message: "User created successfully",
		Data: &pb.User{
			Id:    user.ID,
			Email: user.Email,
		},
	}, nil
}
