package calendars

import (
	"context"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
)

// CheckCalendarOverlap checks if a new calendar would overlap with existing calendars
// for the same owner within the specified time range.
func CheckCalendarOverlap(ctx context.Context, store db.Store, arg db.ListCalendarsWithinRangeParams) error {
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

// CreateCalendarService handles the CreateCalendar RPC request.
// It validates the calendar doesn't overlap with existing calendars,
// creates the calendar, and returns the created entity.
func (h *Handler) CreateCalendarService(ctx context.Context, req *timesensev1.CreateCalendarRequest) (*timesensev1.CreateCalendarResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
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

		if err := CheckCalendarOverlap(ctx, h.store, arg); err != nil {
			return nil, connect.NewError(
				connect.CodeAlreadyExists,
				err,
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