package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/MaraSystems/timesense/pb"
)

var ErrUserDoesNotExist = errors.New("user does not exist")

func (s *Handler) GetUserService(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := s.store.GetUserById(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserDoesNotExist
		}
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	return &pb.GetUserResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data: &pb.User{
			Id:    user.ID,
			Email: user.Email,
		},
	}, nil
}
