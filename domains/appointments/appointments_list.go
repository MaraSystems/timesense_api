package appointments

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListAppointmentsService(ctx context.Context, req *pb.ListAppointmentsRequest) (*pb.ListAppointmentsResponse, error) {
	arg := db.ListAppointmentsParams{
		CalendarID: req.CalendarId,
		Limit:      req.Limit + 1,
		Offset:     req.Offset * req.Limit,
	}

	appointments, err := h.store.ListAppointments(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	appointmentResponse := []*pb.Appointment{}
	for i, a := range appointments {
		if i >= int(req.Limit) {
			break
		}
		appointmentResponse = append(appointmentResponse, PBResponse(a))
	}

	return &pb.ListAppointmentsResponse{
		Success: true,
		Data:    appointmentResponse,
	}, nil
}