package api

import (
	"context"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
)

func (s *Server) CreateUser(ctx context.Context, req *timesensev1.CreateUserRequest) (*timesensev1.CreateUserResponse, error) {
	return s.userHandler.CreateUserService(ctx, req)
}

func (s *Server) GetUser(ctx context.Context, req *timesensev1.GetUserRequest) (*timesensev1.GetUserResponse, error) {
	return s.userHandler.GetUserService(ctx, req)
}
