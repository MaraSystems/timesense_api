package users

import (
	"context"
	"database/sql"
	"errors"

	"connectrpc.com/connect"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// LoginService handles the Login RPC request.
// It authenticates a user with email and password, returning a JWT token on success.
func (h *Handler) LoginService(ctx context.Context, req *timesensev1.LoginRequest) (*timesensev1.LoginResponse, error) {
	user, err := h.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	err = utils.VerifyPassword(user.HashedPassword, req.Password)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("incorrect password"))
	}

	token, err := h.tokenMaker.Create(req.Email, h.config.AccessDuration)
	if err != nil {
		return nil, utils.InternalError(err)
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
