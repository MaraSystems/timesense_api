package calendars

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ErrCalendarDoesNotExist is returned when a calendar cannot be found.
var ErrCalendarDoesNotExist = connect.NewError(connect.CodeInternal, errors.New("calendar does not exist"))

// PBResponse converts a database Calendar model to its protobuf representation.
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

// GetCachedCalendarService retrieves a calendar by ID from cache or database.
// It uses lazy loading to cache the result on first access.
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

// GetCalendarService handles the GetCalendar RPC request.
// It retrieves a calendar by ID and returns its details.
func (h *Handler) GetCalendarService(ctx context.Context, req *timesensev1.GetCalendarRequest) (*timesensev1.GetCalendarResponse, error) {
	calendar, err := GetCachedCalendarService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	return &timesensev1.GetCalendarResponse{
		Success: true,
		Message: "Calendar retrieved successfully",
		Data:    PBResponse(*calendar),
	}, nil
}