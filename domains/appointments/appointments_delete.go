package appointments

import (
	"context"
	"database/sql"

	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteAppointmentService(ctx context.Context, req *pb.DeleteAppointmentRequest) (*pb.DeleteAppointmentResponse, error) {
	err := h.store.DeleteAppointment(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.DeleteAppointmentResponse{
		Success: true,
		Message: "Appointment deleted successfully",
	}, nil
}