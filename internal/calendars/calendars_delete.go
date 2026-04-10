package calendars

import (
	"context"
	"database/sql"
	"errors"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// DeleteCalendarService handles the DeleteCalendar RPC request.
// It validates ownership and deletes the calendar from the database.
func (h *Handler) DeleteCalendarService(ctx context.Context, req *timesensev1.DeleteCalendarRequest) (*timesensev1.DeleteCalendarResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
		)
	}

	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	if calendar.OwnerID != user.ID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("not authorized to delete this calendar"))
	}

	err = h.store.DeleteCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	return &timesensev1.DeleteCalendarResponse{
		Success: true,
		Message: "Calendar deleted successfully",
	}, nil
}