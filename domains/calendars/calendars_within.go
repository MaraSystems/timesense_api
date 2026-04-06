package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListCalendarInRangeService(ctx context.Context, req *pb.ListCalendarsInRangeRequest) (*pb.ListCalendarsInRangeResponse, error) {
	arg := db.ListCalendarsWithinRangeParams{
		OwnerID:   req.OwnerId,
		LiveAt:    req.LiveAt.AsTime(),
		ExpireAt:  req.ExpireAt.AsTime(),
		StartTime: *req.StartTime,
		StopTime:  *req.StopTime,
	}

	calendars, err := h.store.ListCalendarsWithinRange(ctx, arg)
	if err == nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	calendarResponse := []*pb.Calendar{}
	for _, c := range calendars {
		calendarResponse = append(calendarResponse, PBResponse(c))
	}

	res := &pb.ListCalendarsInRangeResponse{
		Success: true,
		Data:    calendarResponse,
	}

	return res, nil
}
