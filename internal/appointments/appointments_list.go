package appointments

import (
	"context"
	"database/sql"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func parseListAppointmentParams(req *timesensev1.ListAppointmentsRequest) db.ListAppointmentsParams {
	arg := db.ListAppointmentsParams{
		PageSize:   req.Limit + 1,
		PageOffset: req.Offset,
	}

	if req.CalendarId != nil {
		arg.CalendarID = sql.NullInt64{Int64: *req.CalendarId, Valid: true}
	}

	if req.BookerId != nil {
		arg.BookerID = sql.NullInt64{Int64: *req.BookerId, Valid: true}
	}

	if req.LiveAt != nil {
		arg.LiveAt = sql.NullTime{Time: req.LiveAt.AsTime(), Valid: true}
	}

	if req.ExpireAt != nil {
		arg.ExpireAt = sql.NullTime{Time: req.ExpireAt.AsTime(), Valid: true}
	}

	return arg
}

func (h *Handler) ListAppointmentsService(ctx context.Context, req *timesensev1.ListAppointmentsRequest) (*timesensev1.ListAppointmentsResponse, error) {
	arg := parseListAppointmentParams(req)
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
