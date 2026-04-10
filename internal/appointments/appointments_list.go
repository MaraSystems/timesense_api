package appointments

import (
	"context"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListAppointmentsService(ctx context.Context, req *timesensev1.ListAppointmentsRequest) (*timesensev1.ListAppointmentsResponse, error) {
	arg := db.ListAppointmentsParams{
		PageSize:   req.Limit + 1,
		PageOffset: req.Offset * req.Limit,
	}

	if req.CalendarId != nil {
		arg.CalendarID = *req.CalendarId
	}

	if req.BookerId != nil {
		arg.BookerID = *req.BookerId
	}

	if req.LiveAt != nil {
		arg.LiveAt = req.LiveAt.AsTime()
	}

	if req.ExpireAt != nil {
		arg.ExpireAt = req.ExpireAt.AsTime()
	}

	fmt.Println(arg)

	appointments, err := h.store.ListAppointments(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	appointmentResponse := []*timesensev1.Appointment{}
	for i, a := range appointments {
		if i >= int(req.Limit) {
			break
		}
		appointmentResponse = append(appointmentResponse, PBResponse(a))
	}

	return &timesensev1.ListAppointmentsResponse{
		Success: true,
		Data:    appointmentResponse,
	}, nil
}
