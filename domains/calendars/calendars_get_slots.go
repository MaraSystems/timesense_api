package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) GetCalendarSlotsService(ctx context.Context, req *pb.GetCalendarSlotsRequest) (*pb.GetCalendarSlotsResponse, error) {
	calendar, err := h.GetCachedCalendarService(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalenderDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	var days []string
	for _, n := range calendar.WeekDays {
		days = append(days, strconv.Itoa(int(n)))
	}

	spec := fmt.Sprintf("0 0 * * %s", strings.Join(days, ","))
	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), calendar.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), calendar.ExpireAt.Unix()), 0)
	bookedSpecs := []string{}
	occurrences, next, err := utils.GetOccurrences(spec, liveAt, expireAt, calendar.StartTime, calendar.StopTime, calendar.SlotDuration, bookedSpecs)

	return &pb.GetCalendarSlotsResponse{
		Success: true,
		Data: &pb.CalendarSlotPage{
			Data: occurrences,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
