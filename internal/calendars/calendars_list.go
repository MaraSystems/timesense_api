package calendars

import (
	"context"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// ListCalendarService handles the ListCalendars RPC request.
// It retrieves all calendars owned by the authenticated user with pagination support.
func (h *Handler) ListCalendarService(ctx context.Context, req *timesensev1.ListCalendarsRequest) (*timesensev1.ListCalendarsResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
		)
	}

	arg := db.ListCalendarsParams{
		OwnerID: user.ID,
		Limit:   req.Limit + 1,
		Offset:  req.Offset,
	}

	calendars, err := h.store.ListCalendars(ctx, arg)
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