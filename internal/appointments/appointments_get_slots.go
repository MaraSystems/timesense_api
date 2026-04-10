package appointments

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// GetAppointmentSlotsService handles the GetAppointmentSlots RPC request.
// It retrieves all available time slots for an appointment within a specified date range.
func (h *Handler) GetAppointmentSlotsService(ctx context.Context, req *timesensev1.GetAppointmentSlotsRequest) (*timesensev1.GetAppointmentSlotsResponse, error) {
	appointment, err := GetCachedAppointmentService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	calendar, err := calendars.GetCachedCalendarService(ctx, h.store, h.cache, appointment.CalendarID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, calendars.ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	hour, minute := utils.ParseTime(appointment.StartTime)
	appointmentSpec := utils.NewSpec(minute, hour, appointment.Days, appointment.Months, string(appointment.Recurrence))
	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), appointment.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), appointment.ExpireAt.Unix()), 0)

	occurrences, next, err := utils.GetOccurrences(appointmentSpec, liveAt, expireAt, appointment.StartTime, appointment.StopTime, calendar.SlotDuration, map[int64]string{})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to fetch appointment occurrences: %s", err))
	}

	return &timesensev1.GetAppointmentSlotsResponse{
		Success: true,
		Data: &timesensev1.SlotPage{
			Data: occurrences,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
