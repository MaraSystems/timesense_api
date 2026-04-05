package api

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"github.com/MaraSystems/timesense/pb"
)

var ErrUserAlreadyExists = errors.New("user with the given email already exists")

func (s *Server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	// validate the request
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, errors.New("invalid email address")
	}

	existingUser, err := s.Store.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, ErrUserAlreadyExists
	}

	user, err := s.Store.CreateUser(ctx, req.Email)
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
