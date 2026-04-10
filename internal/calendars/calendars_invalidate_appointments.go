package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

func InvalidateAppointemnts(ctx context.Context, store db.QueryStore, cache *redis.Client, calendar db.Calendar) error {
	calendarSpec := utils.NewSpec(0, 0, calendar.WeekDays, []int32{}, string(db.RecurrenceTypeWeekly))
	calendarSlots, err := utils.AvailableSlots(calendarSpec, calendar.StartTime, calendar.StopTime, calendar.LiveAt, calendar.ExpireAt, calendar.SlotDuration)
	if err != nil {
		return fmt.Errorf("failed to invalidate calendar appointments: %s", err)
	}

	bookedSpecs, err := GetCalendarAppointmentSpecs(ctx, store, cache, calendar.ID, 0)
	if err != nil {
		return fmt.Errorf("failed to invalidate calendar appointments: %s", err)
	}

	for _, spec := range bookedSpecs {
		bookingSlots, err := utils.SpecSlots(spec, calendar.StartTime, calendar.StopTime, calendar.LiveAt, calendar.ExpireAt)
		if err != nil {
			return fmt.Errorf("failed to invalidate calendar appointments: %s", err)
		}

		for _, slot := range bookingSlots {
			valid := slices.Contains(calendarSlots, slot)
			if !valid {
				_, err := store.UpdateAppointment(ctx, db.UpdateAppointmentParams{
					Rebook: sql.NullBool{Bool: true, Valid: true},
				})
				if err != nil {
					return fmt.Errorf("failed to invalidate calendar appointments: %s", err)
				}
			}
		}
	}

	return nil
}
