package api

import (
	"context"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
)

func (s *Server) CreateAppointment(ctx context.Context, req *timesensev1.CreateAppointmentRequest) (*timesensev1.CreateAppointmentResponse, error) {
	return s.appointmentHandler.CreateAppointmentService(ctx, req)
}

func (s *Server) GetAppointment(ctx context.Context, req *timesensev1.GetAppointmentRequest) (*timesensev1.GetAppointmentResponse, error) {
	return s.appointmentHandler.GetAppointmentService(ctx, req)
}

func (s *Server) GetAppointmentSlots(ctx context.Context, req *timesensev1.GetAppointmentSlotsRequest) (*timesensev1.GetAppointmentSlotsResponse, error) {
	return s.appointmentHandler.GetAppointmentSlotsService(ctx, req)
}

func (s *Server) ListAppointments(ctx context.Context, req *timesensev1.ListAppointmentsRequest) (*timesensev1.ListAppointmentsResponse, error) {
	return s.appointmentHandler.ListAppointmentsService(ctx, req)
}

func (s *Server) UpdateAppointment(ctx context.Context, req *timesensev1.UpdateAppointmentRequest) (*timesensev1.UpdateAppointmentResponse, error) {
	return s.appointmentHandler.UpdateAppointmentService(ctx, req)
}

func (s *Server) DeleteAppointment(ctx context.Context, req *timesensev1.DeleteAppointmentRequest) (*timesensev1.DeleteAppointmentResponse, error) {
	return s.appointmentHandler.DeleteAppointmentService(ctx, req)
}
