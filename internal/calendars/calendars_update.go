package calendars

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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

func (h *Handler) UpdateCalendarService(ctx context.Context, req *timesensev1.UpdateCalendarRequest) (*timesensev1.UpdateCalendarResponse, error) {
	user, err := interceptors.UserFromContext(ctx, h.store, h.cache)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			err.Error(),
		)
	}

	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	// Validate booker authorization
	if calendar.OwnerID != user.ID {
		return nil, status.Errorf(codes.PermissionDenied, "not authorized to update this calendar")
	}

	if !req.AllowOverlap {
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

		if err := checkOverlap(ctx, h.store, arg); err != nil {
			return nil, status.Error(
				codes.AlreadyExists,
				err.Error(),
			)
		}
	}

	arg := DBUpdate(req)
	arg.OwnerID = user.ID

	var updatedCalendar db.Calendar
	err = h.store.ExecuteTx(ctx, func(q *db.Queries) error {
		updatedCalendar, err = h.store.UpdateCalendar(ctx, arg)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	key := fmt.Sprintf("calendars:%d", req.Id)
	h.cache.Del(ctx, key)

	return &timesensev1.UpdateCalendarResponse{
		Success: true,
		Message: "Calendar updated successfully",
		Data:    PBResponse(updatedCalendar),
	}, nil
}
