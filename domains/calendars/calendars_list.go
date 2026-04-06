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
		Limit:   req.Limit + 1,
		Offset:  req.Offset * req.Limit,
	}

	calendars, err := h.store.ListCalendars(ctx, arg)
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

	res := &pb.ListCalendarsResponse{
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
