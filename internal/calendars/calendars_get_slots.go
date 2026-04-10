package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

// GetCalendarAppointmentSpecs retrieves the cron specifications for all appointments
// belonging to a calendar. It uses Redis cache for lazy loading and supports ignoring
// a specific appointment ID to exclude it from the results.
func GetCalendarAppointmentSpecs(ctx context.Context, store db.QueryStore, cache *redis.Client, id int64, ignore int64) (specs map[int64]string, err error) {
	key := fmt.Sprintf("calendar:%d:appointments", id)
	loader := func() (any, error) {
		appointments, err := store.ListCalendarAppointments(ctx, id)
		if err != nil {
			return nil, err
		}
		appointmentsSpecs := make(map[int64]string)
		for _, booking := range appointments {
			if booking.ID == ignore {
				continue
			}
			hour, minute := utils.ParseTime(booking.StartTime)
			appointmentsSpecs[booking.ID] = utils.NewSpec(minute, hour, booking.Days, booking.Months, string(booking.Recurrence))
		}
		return appointmentsSpecs, nil
	}

	err = utils.LazyLoad(ctx, cache, key, &specs, loader)
	return
}

// GetCalendarSlotsService handles the GetCalendarSlots RPC request.
// It retrieves all available time slots for a calendar within a specified date range.
func (h *Handler) GetCalendarSlotsService(ctx context.Context, req *timesensev1.GetCalendarSlotsRequest) (*timesensev1.GetCalendarSlotsResponse, error) {
	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	bookedSpecs, err := GetCalendarAppointmentSpecs(ctx, h.store, h.cache, req.Id, 0)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to fetch calendar appointments: %s", err))
	}

	months := []int32{}
	spec := utils.NewSpec(0, 0, calendar.WeekDays, months, string(db.RecurrenceTypeWeekly))
	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), calendar.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), calendar.ExpireAt.Unix()), 0)

	occurrences, next, err := utils.GetOccurrences(spec, liveAt, expireAt, calendar.StartTime, calendar.StopTime, calendar.SlotDuration, bookedSpecs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to fetch calendar occurrences: %s", err))
	}

	return &timesensev1.GetCalendarSlotsResponse{
		Success: true,
		Data: &timesensev1.SlotPage{
			Data: occurrences,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
