package api

import (
	"context"

	pb "github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) CreateCalendarService(ctx context.Context, req *pb.CreateCalendarRequest) (*pb.CreateCalendarResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.CreateCalendarService(ctx, req)
}

func (s *Server) GetCalenderService(ctx context.Context, req *pb.GetCalendarRequest) (*pb.GetCalendarResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.GetCalenderService(ctx, req)
}

func (s *Server) ListCalendarService(ctx context.Context, req *pb.ListCalendarsRequest) (*pb.ListCalendarsResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.ListCalendarService(ctx, req)
}

func (s *Server) ListCalendarInRangeService(ctx context.Context, req *pb.ListCalendarsInRangeRequest) (*pb.ListCalendarsInRangeResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.ListCalendarInRangeService(ctx, req)
}

func (s *Server) UpdateCalendarService(ctx context.Context, req *pb.UpdateCalendarRequest) (*pb.UpdateCalendarResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.UpdateCalendarService(ctx, req)
}

func (s *Server) DeleteCalenderService(ctx context.Context, req *pb.DeleteCalendarRequest) (*pb.DeleteCalendarResponse, error) {
	if err := s.validator.Validate(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return s.calendarHander.DeleteCalenderService(ctx, req)
}
