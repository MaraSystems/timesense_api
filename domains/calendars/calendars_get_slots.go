package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetCalendarAppointmentSpecs(ctx context.Context, store db.Store, cache *redis.Client, id int64, ignore int64) (specs []string, err error) {
	key := fmt.Sprintf("calendar:%d:appointments", id)
	loader := func() (any, error) {
		bookings, err := store.ListCalendarAppointments(ctx, id)
		if err != nil {
			return nil, err
		}

		bookingSpecs := []string{}
		for _, book := range bookings {
			if book.ID == ignore {
				continue
			}

			bookingSpecs = append(bookingSpecs, utils.DaysToSpec(book.Days, book.Months, string(book.Recurrence)))
		}

		return specs, nil
	}

	err = utils.LazyLoad(ctx, cache, key, &specs, loader)
	return
}

func (h *Handler) GetCalendarSlotsService(ctx context.Context, req *pb.GetCalendarSlotsRequest) (*pb.GetCalendarSlotsResponse, error) {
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
	spec := utils.DaysToSpec(calendar.WeekDays, months, string(db.RecurrenceTypeWeekly))
	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), calendar.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), calendar.ExpireAt.Unix()), 0)

	occurrences, next, err := utils.GetOccurrences(spec, liveAt, expireAt, calendar.StartTime, calendar.StopTime, calendar.SlotDuration, bookedSpecs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch calendar occurrences: %s", err)
	}

	return &pb.GetCalendarSlotsResponse{
		Success: true,
		Data: &pb.CalendarSlotPage{
			Data: occurrences,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
