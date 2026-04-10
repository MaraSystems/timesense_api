package appointments

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

// ToDBRecurrence converts a protobuf recurrence type to its database equivalent.
func ToDBRecurrence(r timesensev1.Recurrence) db.RecurrenceType {
	switch r {
	case timesensev1.Recurrence_RECURRENCE_WEEKLY:
		return db.RecurrenceTypeWeekly
	case timesensev1.Recurrence_RECURRENCE_MONTHLY:
		return db.RecurrenceTypeMonthly
	default:
		return db.RecurrenceTypeNone
	}
}

// ValidateWeekDays validates that weekly appointment days are within valid range.
// It ensures no more than 7 days are provided and each day is between 0-6.
func ValidateWeekDays(days []int32) error {
	numDays := len(days)
	if numDays > 7 {
		return fmt.Errorf("invalid weekly appointment days: expects at most 7days, got: %d", numDays)
	}

	for _, d := range days {
		if d > 6 {
			return fmt.Errorf("invalid weekly appointment days: each day must range from 0 to 6")
		}
	}
	return nil
}

// ValidateAppointmentRangeParams contains parameters for validating appointment ranges.
type ValidateAppointmentRangeParams struct {
	CalendarId int64
	LiveAt     time.Time
	ExpireAt   time.Time
	StartTime  int32
	StopTime   int32
	Days       []int32
	Months     []int32
	Recurrence string
}

// ValidateAppointmentRange validates that an appointment falls within the calendar's
// date and time range constraints.
func ValidateAppointmentRange(cal *db.Calendar, arg ValidateAppointmentRangeParams) error {
	if cal.LiveAt.After(arg.LiveAt) || cal.ExpireAt.Before(arg.ExpireAt) {
		return fmt.Errorf("appointment is not within calendar date range")
	}

	if cal.StartTime > arg.StartTime || cal.StopTime < arg.StopTime {
		return fmt.Errorf("appointment is not within calendar time range")
	}

	return nil
}

// ValidateOverlaps checks if a new appointment overlaps with existing appointments
// in the same calendar. The ignoreAppointmentID parameter allows excluding a specific
// appointment from overlap checking (useful for updates).
func ValidateOverlaps(ctx context.Context, store db.Store, cache *redis.Client, cal *db.Calendar, arg ValidateAppointmentRangeParams, ignoreAppointmentID int64) error {
	bookedSpecs, err := calendars.GetCalendarAppointmentSpecs(ctx, store, cache, arg.CalendarId, ignoreAppointmentID)
	if err != nil {
		return connect.NewError(connect.CodeInternal, fmt.Errorf("failed to fetch calendar appointments: %s", err))
	}

	months := []int32{} // runs every month
	calendarSpec := utils.NewSpec(0, 0, cal.WeekDays, months, string(db.RecurrenceTypeWeekly))

	hour, minute := utils.ParseTime(arg.StartTime)
	appointmentSpec := utils.NewSpec(minute, hour, arg.Days, arg.Months, arg.Recurrence)

	overlaps, err := utils.GetOccurrenceOverlaps(calendarSpec, arg.LiveAt, arg.ExpireAt, arg.StartTime, arg.StopTime, cal.SlotDuration, bookedSpecs, appointmentSpec)
	if err != nil {
		return connect.NewError(connect.CodeInternal, fmt.Errorf("failed to fetch calendar occurrences: %s", err))
	}

	if len(overlaps) > 0 {
		return connect.NewError(connect.CodeAlreadyExists, fmt.Errorf("overlap noticed: appointment overlaps with %d slots", len(overlaps)))
	}

	return nil
}

// CreateAppointmentService handles the CreateAppointment RPC request.
// It validates the appointment, checks for overlaps, and creates the appointment.
func (h *Handler) CreateAppointmentService(ctx context.Context, req *timesensev1.CreateAppointmentRequest) (*timesensev1.CreateAppointmentResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
		)
	}

	if req.Recurrence == timesensev1.Recurrence_RECURRENCE_WEEKLY {
		if err := ValidateWeekDays(req.Days.Values); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}

	cal, err := calendars.GetCachedCalendarService(ctx, h.store, h.cache, req.CalendarId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, calendars.ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	validateArg := ValidateAppointmentRangeParams{
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
		CalendarId: req.CalendarId,
		Days:       req.Days.Values,
		Recurrence: req.Recurrence.String(),
		Months:     req.Months.Values,
	}

	if err := ValidateAppointmentRange(cal, validateArg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	if err := ValidateOverlaps(ctx, h.store, h.cache, cal, validateArg, 0); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	arg := db.CreateAppointmentParams{
		CalendarID: req.CalendarId,
		BookerID:   user.ID,
		Title:      req.Title,
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		Days:       req.Days.GetValues(),
		Months:     req.Months.GetValues(),
		Recurrence: ToDBRecurrence(req.Recurrence),
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
	}

	appointment, err := h.store.ExecuteTx(ctx, func(q *db.Queries) (any, error) {
		return q.CreateAppointment(ctx, arg)
	})
	if err != nil {
		return nil, utils.InternalError(err)
	}

	key := fmt.Sprintf("calendar:%d:appointments", cal.ID)
	h.cache.Del(ctx, key)

	return &timesensev1.CreateAppointmentResponse{
		Success: true,
		Message: "Appointment created successfully",
		Data:    PBResponse(appointment.(db.Appointment)),
	}, nil
}
