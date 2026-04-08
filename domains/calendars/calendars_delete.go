package calendars

import (
	"context"
	"database/sql"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteCalendarService(ctx context.Context, req *timesensev1.DeleteCalendarRequest) (*timesensev1.DeleteCalendarResponse, error) {
	err := h.store.DeleteCalendar(ctx, req.GetId())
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
