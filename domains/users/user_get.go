package users

import (
	"context"
	"database/sql"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrUserDoesNotExist = status.Errorf(codes.Internal, "user does not exist")

func PBResponse(user db.User) *pb.User {
	return &pb.User{
		Id:    user.ID,
		Email: user.Email,
	}
}

func (s *Handler) GetUserService(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := s.store.GetUserById(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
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
