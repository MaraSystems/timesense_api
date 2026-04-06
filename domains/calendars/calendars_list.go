package calendars

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListCalendarService(ctx context.Context, req *pb.ListCalendarsRequest) (*pb.ListCalendarsResponse, error) {
	arg := db.ListCalendarsParams{
		OwnerID: req.OwnerId,
		Limit:   req.Limit,
		Offset:  req.Offset,
	}

	calendars, err := h.store.ListCalendars(ctx, arg)
	if err == nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	calendarResponse := []*pb.Calendar{}
	for _, c := range calendars {
		calendarResponse = append(calendarResponse, PBResponse(c))
	}

	res := &pb.ListCalendarsResponse{
		Success: true,
		Data:    calendarResponse,
	}

	return res, nil
}
