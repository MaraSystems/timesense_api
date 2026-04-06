package calendars

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) UpdateCalendarService(ctx context.Context, req *pb.UpdateCalendarRequest) (*pb.UpdateCalendarResponse, error) {
	calendar, err := h.store.GetCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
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
			OwnerID:   req.OwnerId,
			LiveAt:    liveAt,
			ExpireAt:  expireAt,
			StartTime: startTime,
			StopTime:  stopTime,
		}

		if err := checkOverlap(ctx, h.store, arg); err != nil {
			return nil, status.Errorf(
				codes.AlreadyExists,
				err.Error(),
			)
		}
	}

	arg := db.UpdateCalendarParams{
		OwnerID:      req.OwnerId,
		Title:        *req.Title,
		SlotDuration: *req.SlotDuration,
		LiveAt:       req.LiveAt.AsTime(),
		ExpireAt:     req.ExpireAt.AsTime(),
		StartTime:    *req.StartTime,
		StopTime:     *req.StopTime,
		WeekDays:     req.WeekDays.Values,
	}

	calendar, err = h.store.UpdateCalendar(ctx, arg)
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	return &pb.UpdateCalendarResponse{
		Success: true,
		Message: "Calendar updated successfully",
		Data:    PBResponse(calendar),
	}, nil
}
