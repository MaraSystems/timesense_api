package api

import (
	"context"

	"github.com/MaraSystems/timesense/pb"
)

func (s *Server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	return s.userHandler.CreateUserService(ctx, req)
}

func (s *Server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	return s.userHandler.GetUserService(ctx, req)
}
