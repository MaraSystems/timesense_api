package calendars

import (
	"context"
	"fmt"
	"strings"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func checkOverlap(ctx context.Context, store db.Store, arg db.ListCalendarsWithinRangeParams) error {
	calendars, err := store.ListCalendarsWithinRange(ctx, arg)
	if err == nil && len(calendars) != 0 {
		titles := make([]string, len(calendars))
		for i, c := range calendars {
			titles[i] = c.Title
		}

		return fmt.Errorf(
			"calendar conflict: overlap with existing calendar(s): %s",
			strings.Join(titles, ", "),
		)
	}

	return nil
}

func (h *Handler) CreateCalendarService(ctx context.Context, req *timesensev1.CreateCalendarRequest) (*timesensev1.CreateCalendarResponse, error) {
	user, err := interceptors.PayloadFromContext(ctx, h.store, h.cache)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			err.Error(),
		)
	}

	if !req.AllowOverlap {
		arg := db.ListCalendarsWithinRangeParams{
			OwnerID:   user.ID,
			LiveAt:    req.LiveAt.AsTime(),
			ExpireAt:  req.ExpireAt.AsTime(),
			StartTime: req.StartTime,
			StopTime:  req.StopTime,
		}

		if err := checkOverlap(ctx, h.store, arg); err != nil {
			return nil, status.Error(
				codes.AlreadyExists,
				err.Error(),
			)
		}
	}

	weekdays := req.WeekDays.Values
	if len(weekdays) == 0 {
		weekdays = []int32{1, 2, 3, 4, 5, 6, 7}
	}

	arg := db.CreateCalendarParams{
		OwnerID:      user.ID,
		Title:        req.Title,
		SlotDuration: req.SlotDuration,
		LiveAt:       req.LiveAt.AsTime(),
		ExpireAt:     req.ExpireAt.AsTime(),
		StartTime:    req.StartTime,
		StopTime:     req.StopTime,
		WeekDays:     weekdays,
	}

	calendar, err := h.store.CreateCalendar(ctx, arg)
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	return &timesensev1.CreateCalendarResponse{
		Success: true,
		Message: "Calendar created successfully",
		Data:    PBResponse(calendar),
	}, nil
}
