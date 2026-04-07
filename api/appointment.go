package api

import (
	"context"

	pb "github.com/MaraSystems/timesense/pb"
)

func (s *Server) CreateAppointment(ctx context.Context, req *pb.CreateAppointmentRequest) (*pb.CreateAppointmentResponse, error) {
	return s.appointmentHandler.CreateAppointmentService(ctx, req)
}

func (s *Server) GetAppointment(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.GetAppointmentResponse, error) {
	return s.appointmentHandler.GetAppointmentService(ctx, req)
}

func (s *Server) ListAppointments(ctx context.Context, req *pb.ListAppointmentsRequest) (*pb.ListAppointmentsResponse, error) {
	return s.appointmentHandler.ListAppointmentsService(ctx, req)
}

func (s *Server) UpdateAppointment(ctx context.Context, req *pb.UpdateAppointmentRequest) (*pb.UpdateAppointmentResponse, error) {
	return s.appointmentHandler.UpdateAppointmentService(ctx, req)
}

func (s *Server) DeleteAppointment(ctx context.Context, req *pb.DeleteAppointmentRequest) (*pb.DeleteAppointmentResponse, error) {
	return s.appointmentHandler.DeleteAppointmentService(ctx, req)
}
