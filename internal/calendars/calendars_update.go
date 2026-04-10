package calendars

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// DBUpdate creates a database update parameter struct from an update request.
// It only includes fields that are explicitly set in the request.
func DBUpdate(req *timesensev1.UpdateCalendarRequest) db.UpdateCalendarParams {
	arg := db.UpdateCalendarParams{
		ID: req.GetId(),
	}

	if req.Title != nil {
		arg.Title = *req.Title
	}
	if req.SlotDuration != nil {
		arg.SlotDuration = *req.SlotDuration
	}
	if req.LiveAt != nil {
		arg.LiveAt = req.LiveAt.AsTime()
	}
	if req.ExpireAt != nil {
		arg.ExpireAt = req.ExpireAt.AsTime()
	}
	if req.StartTime != nil {
		arg.StartTime = *req.StartTime
	}
	if req.StopTime != nil {
		arg.StopTime = *req.StopTime
	}
	if req.WeekDays != nil {
		arg.WeekDays = req.WeekDays.Values
	}

	return arg
}

// DBWithinRange creates a database query parameter struct for checking calendar overlaps
// based on the update request and existing calendar values.
func DBWithinRange(req *timesensev1.UpdateCalendarRequest, calendar *db.Calendar, user *db.User) db.ListCalendarsWithinRangeParams {
	liveAt := calendar.LiveAt
	if req.LiveAt != nil {
		liveAt = req.LiveAt.AsTime()
	}

	expireAt := calendar.ExpireAt
	if req.ExpireAt != nil {
		expireAt = req.ExpireAt.AsTime()
	}

	startTime := calendar.StartTime
	if req.StartTime != nil {
		startTime = *req.StartTime
	}

	stopTime := calendar.StopTime
	if req.StopTime != nil {
		stopTime = *req.StopTime
	}

	arg := db.ListCalendarsWithinRangeParams{
		OwnerID:   user.ID,
		LiveAt:    liveAt,
		ExpireAt:  expireAt,
		StartTime: startTime,
		StopTime:  stopTime,
	}

	return arg
}

// UpdateCalendarService handles the UpdateCalendar RPC request.
// It validates ownership, checks for overlaps if needed, updates the calendar,
// and invalidates any affected appointments.
func (h *Handler) UpdateCalendarService(ctx context.Context, req *timesensev1.UpdateCalendarRequest) (*timesensev1.UpdateCalendarResponse, error) {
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
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("not authorized to update this calendar"))
	}

	if !req.AllowOverlap {
		arg := DBWithinRange(req, calendar, user)
		if err := CheckCalendarOverlap(ctx, h.store, arg); err != nil {
			return nil, connect.NewError(connect.CodeAlreadyExists, err)
		}
	}

	arg := DBUpdate(req)
	arg.OwnerID = user.ID

	updatedCalendar, err := h.store.ExecuteTx(ctx, func(q *db.Queries) (any, error) {
		c, err := q.UpdateCalendar(ctx, arg)
		if err != nil {
			return nil, err
		}

		err = InvalidateAppointemnts(ctx, q, h.cache, c)
		if err != nil {
			return nil, err
		}

		return c, nil
	})
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	key := fmt.Sprintf("calendars:%d", req.Id)
	h.cache.Del(ctx, key)

	return &timesensev1.UpdateCalendarResponse{
		Success: true,
		Message: "Calendar updated successfully",
		Data:    PBResponse(updatedCalendar.(db.Calendar)),
	}, nil
}