package users

import (
	"context"
	"database/sql"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) LoginService(ctx context.Context, req *timesensev1.LoginRequest) (*timesensev1.LoginResponse, error) {
	user, err := h.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	err = utils.VerifyPassword(user.HashedPassword, req.Password)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "incorrect password")
	}

	token, err := h.tokenMaker.Create(req.Email, h.config.AccessDuration)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.LoginResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data: &timesensev1.Token{
			AccessToken: token,
			User: &timesensev1.User{
				Id:    user.ID,
				Email: user.Email,
			},
		},
	}, nil
}
