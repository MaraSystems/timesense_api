package appointments

import (
	"context"
	"database/sql"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteAppointmentService(ctx context.Context, req *timesensev1.DeleteAppointmentRequest) (*timesensev1.DeleteAppointmentResponse, error) {
	err := h.store.DeleteAppointment(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.DeleteAppointmentResponse{
		Success: true,
		Message: "Appointment deleted successfully",
	}, nil
}
