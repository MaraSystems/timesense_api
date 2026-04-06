package calendars

import (
	"context"
	"errors"
	"fmt"
	"strings"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrCalendarDoesNotExist = errors.New("there are calendars within the set timeframe")

func checkOverlap(ctx context.Context, store db.Store, arg db.ListCalendarsWithinRangeParams) error {
	withinRange, err := store.ListCalendarsWithinRange(ctx, arg)
	if err == nil && len(withinRange) != 0 {
		titles := make([]string, len(withinRange))
		for i, c := range withinRange {
			titles[i] = c.Title
		}

		return fmt.Errorf(
			"calendar conflict: overlap with existing calendar(s): %s",
			strings.Join(titles, ", "),
		)
	}

	return nil
}

func (h *Handler) CreateCalendarService(ctx context.Context, req *pb.CreateCalendarRequest) (*pb.CreateCalendarResponse, error) {
	if !req.AllowOverlap {
		arg := db.ListCalendarsWithinRangeParams{
			OwnerID:   req.OwnerId,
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
		OwnerID:      req.OwnerId,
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

	return &pb.CreateCalendarResponse{
		Success: true,
		Message: "Calendar created successfully",
		Data:    PBResponse(calendar),
	}, nil
}
