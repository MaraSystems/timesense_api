package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListCalendarsInRangeService(ctx context.Context, req *pb.ListCalendarsInRangeRequest) (*pb.ListCalendarsInRangeResponse, error) {
	arg := db.ListCalendarsWithinRangeParams{
		OwnerID:    req.OwnerId,
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		PageSize:   req.Limit + 1,
		PageOffset: req.Offset * req.Limit,
	}

	calendars, err := h.store.ListCalendarsWithinRange(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	calendarResponse := []*pb.Calendar{}
	next := false
	for i, c := range calendars {
		if i > int(req.Limit) {
			next = true
			break
		}

		calendarResponse = append(calendarResponse, PBResponse(c))
	}

	res := &pb.ListCalendarsInRangeResponse{
		Success: true,
		Data: &pb.CalendarPage{
			Limit:  req.Limit,
			Offset: req.Offset,
			Data:   calendarResponse,
			Next:   next,
		},
	}

	return res, nil
}
