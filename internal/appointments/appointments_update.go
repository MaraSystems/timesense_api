package appointments

import (
	"context"
	"database/sql"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) UpdateAppointmentService(ctx context.Context, req *timesensev1.UpdateAppointmentRequest) (*timesensev1.UpdateAppointmentResponse, error) {
	// Get existing appointment
	appointment, err := h.store.GetAppointment(ctx, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	// Validate booker authorization
	if appointment.BookerID != req.BookerId {
		return nil, status.Errorf(codes.PermissionDenied, "not authorized to update this appointment")
	}

	// Get calendar for validation
	cal, err := calendars.GetCachedCalendarService(ctx, h.store, h.cache, appointment.CalendarID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, calendars.ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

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

	// Validate weekly recurrence days
	if recurrence == db.RecurrenceTypeWeekly {
		if err := ValidateWeekDays(days); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	validateArg := ValidateAppointmentRangeParams{
		StartTime:  startTime,
		StopTime:   stopTime,
		LiveAt:     liveAt,
		ExpireAt:   expireAt,
		CalendarId: appointment.CalendarID,
		Days:       days,
		Recurrence: string(recurrence),
		Months:     months,
	}

	if err := ValidateAppointmentRange(cal, validateArg); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := ValidateOverlaps(ctx, h.store, h.cache, cal, validateArg); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Update appointment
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

	updatedAppointment, err := h.store.UpdateAppointment(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.UpdateAppointmentResponse{
		Success: true,
		Message: "Appointment updated successfully",
		Data:    PBResponse(updatedAppointment),
	}, nil
}
