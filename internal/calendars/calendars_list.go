package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListCalendarService(ctx context.Context, req *timesensev1.ListCalendarsRequest) (*timesensev1.ListCalendarsResponse, error) {
	user, err := interceptors.PayloadFromContext(ctx, h.store, h.cache)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			err.Error(),
		)
	}

	arg := db.ListCalendarsParams{
		OwnerID: user.ID,
		Limit:   req.Limit + 1,
		Offset:  req.Offset * req.Limit,
	}

	calendars, err := h.store.ListCalendars(ctx, arg)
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

	res := &timesensev1.ListCalendarsResponse{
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
