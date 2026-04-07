package api

import (
	"context"

	pb "github.com/MaraSystems/timesense/pb"
)

func (s *Server) CreateCalendar(ctx context.Context, req *pb.CreateCalendarRequest) (*pb.CreateCalendarResponse, error) {
	return s.calendarHandler.CreateCalendarService(ctx, req)
}

func (s *Server) GetCalendar(ctx context.Context, req *pb.GetCalendarRequest) (*pb.GetCalendarResponse, error) {
	return s.calendarHandler.GetCalendarService(ctx, req)
}

func (s *Server) GetCalendarSlots(ctx context.Context, req *pb.GetCalendarSlotsRequest) (*pb.GetCalendarSlotsResponse, error) {
	return s.calendarHandler.GetCalendarSlotsService(ctx, req)
}

func (s *Server) ListCalendars(ctx context.Context, req *pb.ListCalendarsRequest) (*pb.ListCalendarsResponse, error) {
	return s.calendarHandler.ListCalendarService(ctx, req)
}

func (s *Server) ListCalendarsInRange(ctx context.Context, req *pb.ListCalendarsInRangeRequest) (*pb.ListCalendarsInRangeResponse, error) {
	return s.calendarHandler.ListCalendarsInRangeService(ctx, req)
}

func (s *Server) UpdateCalendar(ctx context.Context, req *pb.UpdateCalendarRequest) (*pb.UpdateCalendarResponse, error) {
	return s.calendarHandler.UpdateCalendarService(ctx, req)
}

func (s *Server) DeleteCalender(ctx context.Context, req *pb.DeleteCalendarRequest) (*pb.DeleteCalendarResponse, error) {
	return s.calendarHandler.DeleteCalenderService(ctx, req)
}
