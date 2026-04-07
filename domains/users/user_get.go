package users

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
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

func (h *Handler) GetCachedUserService(ctx context.Context, email string) (*db.User, error) {
	data := &db.User{}
	key := fmt.Sprintf("users:%d", email)
	loader := func() (any, error) {
		return h.store.GetUserByEmail(ctx, email)
	}

	if err := utils.LazyLoad(ctx, h.cache, key, data, loader); err != nil {
		return nil, err
	}

	return data, nil
}

func (h *Handler) GetUserService(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := h.GetCachedUserService(ctx, req.Email)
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
