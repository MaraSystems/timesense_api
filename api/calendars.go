package api

import (
	"context"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
)

func (s *Server) CreateCalendar(ctx context.Context, req *timesensev1.CreateCalendarRequest) (*timesensev1.CreateCalendarResponse, error) {
	return s.calendarHandler.CreateCalendarService(ctx, req)
}

func (s *Server) GetCalendar(ctx context.Context, req *timesensev1.GetCalendarRequest) (*timesensev1.GetCalendarResponse, error) {
	return s.calendarHandler.GetCalendarService(ctx, req)
}

func (s *Server) GetCalendarSlots(ctx context.Context, req *timesensev1.GetCalendarSlotsRequest) (*timesensev1.GetCalendarSlotsResponse, error) {
	return s.calendarHandler.GetCalendarSlotsService(ctx, req)
}

func (s *Server) ListCalendars(ctx context.Context, req *timesensev1.ListCalendarsRequest) (*timesensev1.ListCalendarsResponse, error) {
	return s.calendarHandler.ListCalendarService(ctx, req)
}

func (s *Server) ListCalendarsInRange(ctx context.Context, req *timesensev1.ListCalendarsInRangeRequest) (*timesensev1.ListCalendarsInRangeResponse, error) {
	return s.calendarHandler.ListCalendarsInRangeService(ctx, req)
}

func (s *Server) UpdateCalendar(ctx context.Context, req *timesensev1.UpdateCalendarRequest) (*timesensev1.UpdateCalendarResponse, error) {
	return s.calendarHandler.UpdateCalendarService(ctx, req)
}

func (s *Server) DeleteCalendar(ctx context.Context, req *timesensev1.DeleteCalendarRequest) (*timesensev1.DeleteCalendarResponse, error) {
	return s.calendarHandler.DeleteCalendarService(ctx, req)
}
