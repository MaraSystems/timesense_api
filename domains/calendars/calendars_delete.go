package calendars

import (
	"context"
	"database/sql"

	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) DeleteCalenderService(ctx context.Context, req *pb.DeleteCalendarRequest) (*pb.DeleteCalendarResponse, error) {
	err := h.store.DeleteCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalenderDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.DeleteCalendarResponse{
		Success: true,
		Message: "Calender deleted successfully",
	}, nil
}
