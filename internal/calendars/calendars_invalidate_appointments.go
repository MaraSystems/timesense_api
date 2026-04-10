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

// InvalidateAppointemnts checks all appointments in a calendar and marks any that
// fall outside the calendar's available slots as requiring rebooking. This is called
// when a calendar is updated to ensure appointments remain valid.
func InvalidateAppointemnts(ctx context.Context, store db.QueryStore, cache *redis.Client, calendar db.Calendar) error {
	calendarSpec := utils.NewSpec(0, 0, calendar.WeekDays, []int32{}, string(db.RecurrenceTypeWeekly))
	calendarSlots, err := utils.AvailableSlots(calendarSpec, calendar.StartTime, calendar.StopTime, calendar.LiveAt, calendar.ExpireAt, calendar.SlotDuration)
	if err != nil {
		return fmt.Errorf("error fetching available calendar slots: %s", err)
	}

	bookedSpecs, err := GetCalendarAppointmentSpecs(ctx, store, cache, calendar.ID, 0)
	if err != nil {
		return fmt.Errorf("error fetching calendar appointments: %s", err)
	}

	for id, spec := range bookedSpecs {
		bookingSlots, err := utils.SpecSlots(spec, calendar.StartTime, calendar.StopTime, calendar.LiveAt, calendar.ExpireAt)
		if err != nil {
			return fmt.Errorf("error fetching calendar appointments: %s", err)
		}

		for _, slot := range bookingSlots {
			valid := slices.Contains(calendarSlots, slot)
			if !valid {
				_, err := store.InvalidateAppointment(ctx, db.InvalidateAppointmentParams{
					Rebook: sql.NullBool{Bool: true, Valid: true},
					ID:     id,
				})
				if err != nil {
					return fmt.Errorf("error invalidating calendar appointments: %s", err)
				}
			}
		}
	}

	return nil
}
