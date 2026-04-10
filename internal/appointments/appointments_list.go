package appointments

import (
	"context"
	"database/sql"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// DBList creates a database query parameter struct from a list request.
// It handles optional filter fields by setting them to null when not provided.
func DBList(req *timesensev1.ListAppointmentsRequest) db.ListAppointmentsParams {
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

// ListAppointmentsService handles the ListAppointments RPC request.
// It retrieves appointments with optional filtering by calendar, booker, and date range.
func (h *Handler) ListAppointmentsService(ctx context.Context, req *timesensev1.ListAppointmentsRequest) (*timesensev1.ListAppointmentsResponse, error) {
	arg := DBList(req)
	appointments, err := h.store.ListAppointments(ctx, arg)
	if err != nil {
		return nil, utils.InternalError(err)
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
