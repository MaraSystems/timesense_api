package calendars

import (
	"context"
	"database/sql"

	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteCalendarService(ctx context.Context, req *pb.DeleteCalendarRequest) (*pb.DeleteCalendarResponse, error) {
	err := h.store.DeleteCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalendarDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.DeleteCalendarResponse{
		Success: true,
		Message: "Calendar deleted successfully",
	}, nil
}
