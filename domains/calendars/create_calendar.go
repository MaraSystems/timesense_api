package calendars

import (
	"context"
	"errors"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
)

var ErrCalendarAlreadyExists = errors.New("calendar with the given email already exists")

func (h *Handler) CreateCalendarService(ctx context.Context, req *pb.CreateCalendarRequest) (*pb.CreateCalendarResponse, error) {
	if err := utils.ValidateDayTime(req.StartTime); err != nil {
		return nil, fmt.Errorf("invalid start_time: %w", err)
	}

	if err := utils.ValidateDayTime(req.StopTime); err != nil {
		return nil, fmt.Errorf("invalid start_time: %w", err)
	}

	if req.StopTime < req.StartTime {
		return nil, fmt.Errorf("stop_time must be after start_time")
	}

	arg := db.CreateCalendarParams{
		OwnerID:      req.OwnerId,
		Title:        req.Title,
		SlotDuration: req.SlotDuration,
		LifeSpan:     req.LifeSpan,
		StartTime:    req.StartTime,
		StopTime:     req.StopTime,
		DaysOff:      req.DaysOff.Values,
	}

	calendar, err := h.store.CreateCalendar(ctx, arg)
	if err != nil {
		return nil, fmt.Errorf("internal server error: %w", err)
	}

	return &pb.CreateCalendarResponse{
		Success: true,
		Message: "Calendar created successfully",
		Data: &pb.Calendar{
			Id:           calendar.ID,
			OwnerId:      calendar.OwnerID,
			Title:        calendar.Title,
			SlotDuration: calendar.SlotDuration,
			LifeSpan:     calendar.LifeSpan,
			StartTime:    calendar.StartTime,
			StopTime:     calendar.StopTime,
			DaysOff:      &pb.DaysOff{Values: calendar.DaysOff},
		},
	}, nil
}
