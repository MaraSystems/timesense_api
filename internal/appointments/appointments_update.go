package appointments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// DBUpdate creates a database update parameter struct from an update request.
// It preserves existing values for fields not explicitly set in the request.
func DBUpdate(req *timesensev1.UpdateAppointmentRequest, appointment *db.Appointment) db.UpdateAppointmentParams {
	// Use existing values if not provided
	title := appointment.Title
	startTime := appointment.StartTime
	stopTime := appointment.StopTime
	days := appointment.Days
	recurrence := appointment.Recurrence
	months := appointment.Months
	liveAt := appointment.LiveAt
	expireAt := appointment.ExpireAt

	if req.Title != nil {
		title = *req.Title
	}
	if req.StartTime != nil {
		startTime = *req.StartTime
	}
	if req.StopTime != nil {
		stopTime = *req.StopTime
	}
	if req.Days != nil {
		days = req.Days.Values
	}
	if req.Recurrence != nil {
		recurrence = ToDBRecurrence(*req.Recurrence)
	}
	if req.Months != nil {
		months = req.Months.Values
	}
	if req.LiveAt != nil {
		liveAt = req.LiveAt.AsTime()
	}
	if req.ExpireAt != nil {
		expireAt = req.ExpireAt.AsTime()
	}

	arg := db.UpdateAppointmentParams{
		Title:      title,
		StartTime:  startTime,
		StopTime:   stopTime,
		Days:       days,
		Recurrence: recurrence,
		Months:     months,
		LiveAt:     liveAt,
		ExpireAt:   expireAt,
		ID:         req.Id,
	}

	return arg
}

// UpdateAppointmentService handles the UpdateAppointment RPC request.
// It validates ownership, checks for overlaps, updates the appointment, and invalidates cache.
func (h *Handler) UpdateAppointmentService(ctx context.Context, req *timesensev1.UpdateAppointmentRequest) (*timesensev1.UpdateAppointmentResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
		)
	}

	appointment, err := GetCachedAppointmentService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	if appointment.BookerID != user.ID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("not authorized to update this appointment"))
	}

	// Get calendar for validation
	cal, err := calendars.GetCachedCalendarService(ctx, h.store, h.cache, appointment.CalendarID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, calendars.ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	arg := DBUpdate(req, appointment)

	// Validate weekly recurrence days
	if arg.Recurrence == db.RecurrenceTypeWeekly {
		if err := ValidateWeekDays(arg.Days); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}

	validateArg := ValidateAppointmentRangeParams{
		StartTime:  arg.StartTime,
		StopTime:   arg.StopTime,
		LiveAt:     arg.LiveAt,
		ExpireAt:   arg.ExpireAt,
		CalendarId: appointment.CalendarID,
		Days:       arg.Days,
		Recurrence: string(arg.Recurrence),
		Months:     arg.Months,
	}

	if err := ValidateAppointmentRange(cal, validateArg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	if err := ValidateOverlaps(ctx, h.store, h.cache, cal, validateArg, appointment.ID); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	updatedAppointment, err := h.store.ExecuteTx(ctx, func(q *db.Queries) (any, error) {
		return q.UpdateAppointment(ctx, arg)
	})
	if err != nil {
		return nil, utils.InternalError(err)
	}

	key := fmt.Sprintf("calendar:%d:appointments", cal.ID)
	h.cache.Del(ctx, key)

	key = fmt.Sprintf("appointments:%d", req.Id)
	h.cache.Del(ctx, key)

	return &timesensev1.UpdateAppointmentResponse{
		Success: true,
		Message: "Appointment updated successfully",
		Data:    PBResponse(updatedAppointment.(db.Appointment)),
	}, nil
}
