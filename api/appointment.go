package api

import (
	"context"

	pb "github.com/MaraSystems/timesense/pb"
)

func (s *Server) GetAppointment(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.GetAppointmentResponse, error) {
	return s.appointmentHandler.GetAppointmentService(ctx, req)
}
