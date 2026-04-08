package calendars

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ErrCalendarDoesNotExist = status.Errorf(codes.Internal, "calendar does not exist")

func PBResponse(calendar db.Calendar) *timesensev1.Calendar {
	return &timesensev1.Calendar{
		Id:           calendar.ID,
		OwnerId:      calendar.OwnerID,
		Title:        calendar.Title,
		SlotDuration: calendar.SlotDuration,
		LiveAt:       timestamppb.New(calendar.LiveAt),
		ExpireAt:     timestamppb.New(calendar.ExpireAt),
		StartTime:    calendar.StartTime,
		StopTime:     calendar.StopTime,
		WeekDays:     &timesensev1.WeekDays{Values: calendar.WeekDays},
		CreatedAt:    timestamppb.New(calendar.CreatedAt.Time),
		UpdatedAt:    timestamppb.New(calendar.UpdatedAt.Time),
	}
}

func GetCachedCalendarService(ctx context.Context, store db.Store, cache *redis.Client, id int64) (*db.Calendar, error) {
	data := &db.Calendar{}
	key := fmt.Sprintf("calendars:%d", id)
	loader := func() (any, error) {
		return store.GetCalendar(ctx, id)
	}

	if err := utils.LazyLoad(ctx, cache, key, data, loader); err != nil {
		return nil, err
	}

	return data, nil
}

func (h *Handler) GetCalendarService(ctx context.Context, req *timesensev1.GetCalendarRequest) (*timesensev1.GetCalendarResponse, error) {
	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.GetCalendarResponse{
		Success: true,
		Message: "Calendar retrieved successfully",
		Data:    PBResponse(*calendar),
	}, nil
}
