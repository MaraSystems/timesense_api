package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetCalendarAppointmentSpecs(ctx context.Context, store db.Store, cache *redis.Client, id int64, ignore int64) (specs []string, err error) {
	key := fmt.Sprintf("calendar:%d:appointments", id)
	loader := func() (any, error) {
		appointments, err := store.ListCalendarAppointments(ctx, id)
		if err != nil {
			return nil, err
		}
		appointmentsSpecs := []string{}
		for _, booking := range appointments {
			if booking.ID == ignore {
				continue
			}
			hour, minute := utils.ParseTime(booking.StartTime)
			appointmentsSpecs = append(appointmentsSpecs, utils.NewSpec(minute, hour, booking.Days, booking.Months, string(booking.Recurrence)))
		}
		return appointmentsSpecs, nil
	}

	err = utils.LazyLoad(ctx, cache, key, &specs, loader)
	return
}

func (h *Handler) GetCalendarSlotsService(ctx context.Context, req *timesensev1.GetCalendarSlotsRequest) (*timesensev1.GetCalendarSlotsResponse, error) {
	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	bookedSpecs, err := GetCalendarAppointmentSpecs(ctx, h.store, h.cache, req.Id, 0)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch calendar appointments: %s", err)
	}

	months := []int32{}
	spec := utils.NewSpec(0, 0, calendar.WeekDays, months, string(db.RecurrenceTypeWeekly))
	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), calendar.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), calendar.ExpireAt.Unix()), 0)

	occurrences, next, err := utils.GetOccurrences(spec, liveAt, expireAt, calendar.StartTime, calendar.StopTime, calendar.SlotDuration, bookedSpecs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch calendar occurrences: %s", err)
	}
	fmt.Println(bookedSpecs)

	return &timesensev1.GetCalendarSlotsResponse{
		Success: true,
		Data: &timesensev1.CalendarSlotPage{
			Data: occurrences,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
