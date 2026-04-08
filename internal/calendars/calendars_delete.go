package calendars

import (
	"context"
	"database/sql"

	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteCalendarService(ctx context.Context, req *timesensev1.DeleteCalendarRequest) (*timesensev1.DeleteCalendarResponse, error) {
	user, err := interceptors.PayloadFromContext(ctx, h.store, h.cache)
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

	if calendar.OwnerID != user.ID {
		return nil, status.Errorf(codes.PermissionDenied, "not authorized to delete this calendar")
	}

	err = h.store.DeleteCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.DeleteCalendarResponse{
		Success: true,
		Message: "Calendar deleted successfully",
	}, nil
}
