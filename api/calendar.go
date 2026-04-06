package api

import (
	"context"

	pb "github.com/MaraSystems/timesense/pb"
)

func (s *Server) CreateCalendar(ctx context.Context, req *pb.CreateCalendarRequest) (*pb.CreateCalendarResponse, error) {
	return s.calendarHander.CreateCalendarService(ctx, req)
}

func (s *Server) GetCalendar(ctx context.Context, req *pb.GetCalendarRequest) (*pb.GetCalendarResponse, error) {
	return s.calendarHander.GetCalenderService(ctx, req)
}

func (s *Server) ListCalendars(ctx context.Context, req *pb.ListCalendarsRequest) (*pb.ListCalendarsResponse, error) {
	return s.calendarHander.ListCalendarService(ctx, req)
}

func (s *Server) ListCalendarInRange(ctx context.Context, req *pb.ListCalendarsInRangeRequest) (*pb.ListCalendarsInRangeResponse, error) {
	return s.calendarHander.ListCalendarInRangeService(ctx, req)
}

func (s *Server) UpdateCalendar(ctx context.Context, req *pb.UpdateCalendarRequest) (*pb.UpdateCalendarResponse, error) {
	return s.calendarHander.UpdateCalendarService(ctx, req)
}

func (s *Server) DeleteCalender(ctx context.Context, req *pb.DeleteCalendarRequest) (*pb.DeleteCalendarResponse, error) {
	return s.calendarHander.DeleteCalenderService(ctx, req)
}
