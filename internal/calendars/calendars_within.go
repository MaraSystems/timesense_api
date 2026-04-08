package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListCalendarsInRangeService(ctx context.Context, req *timesensev1.ListCalendarsInRangeRequest) (*timesensev1.ListCalendarsInRangeResponse, error) {
	arg := db.ListCalendarsWithinRangeParams{
		OwnerID:    req.OwnerId,
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		PageSize:   req.Limit + 1,
		PageOffset: req.Offset * req.Limit,
	}

	calendars, err := h.store.ListCalendarsWithinRange(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	calendarResponse := []*timesensev1.Calendar{}
	next := false
	for i, c := range calendars {
		if i > int(req.Limit) {
			next = true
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
