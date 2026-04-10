package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// ListCalendarsInRangeService handles the ListCalendarsInRange RPC request.
// It retrieves calendars within a specified time range with pagination support.
func (h *Handler) ListCalendarsInRangeService(ctx context.Context, req *timesensev1.ListCalendarsInRangeRequest) (*timesensev1.ListCalendarsInRangeResponse, error) {
	arg := db.ListCalendarsWithinRangeParams{
		OwnerID:    req.OwnerId,
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		PageSize:   req.Limit + 1,
		PageOffset: req.Offset,
	}

	calendars, err := h.store.ListCalendarsWithinRange(ctx, arg)
	if err != nil {
		return nil, utils.InternalError(err)
	}

	calendarResponse := []*timesensev1.Calendar{}
	next := len(calendars) > int(req.Limit)
	for i, c := range calendars {
		if i == int(req.Limit) {
			break
		}
		calendarResponse = append(calendarResponse, PBResponse(c))
	}

	res := &timesensev1.ListCalendarsInRangeResponse{
		Success: true,
		Data: &timesensev1.CalendarPage{
			Limit:  req.Limit,
			Offset: req.Offset,
			Data:   calendarResponse,
			Next:   next,
		},
	}

	return res, nil
}