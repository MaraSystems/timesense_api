package calendars

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MaraSystems/timesense/pb"
	"github.com/robfig/cron/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) GetCalendarSlotsService(ctx context.Context, req *pb.GetCalendarSlotsRequest) (*pb.GetCalendarSlotsResponse, error) {
	calendar, err := h.GetCachedCalendarService(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalenderDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	duration := calendar.StopTime - calendar.StartTime
	numDailySlots := duration / calendar.SlotDuration
	occurances := []*pb.CalendarSlot{}

	var days []string
	for _, n := range calendar.WeekDays {
		days = append(days, strconv.Itoa(int(n)))
	}

	spec := fmt.Sprintf("0 0 * * %s", strings.Join(days, ","))
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(spec)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to parse calendar schedule: %s", err)
	}

	liveAt := time.Unix(max(req.LiveAt.AsTime().Unix(), calendar.LiveAt.Unix()), 0)
	expireAt := time.Unix(min(req.ExpireAt.AsTime().Unix(), calendar.ExpireAt.Unix()), 0)
	next := schedule.Next(liveAt)
	for next.Before(expireAt) {
		for i := range numDailySlots {
			offset := i * calendar.SlotDuration
			startTime := calendar.StartTime + offset

			occurances = append(occurances, &pb.CalendarSlot{
				StartTime: startTime,
				StopTime:  startTime + calendar.SlotDuration,
				Booked:    false,
				Date:      timestamppb.New(next),
			})
		}
		next = schedule.Next(next)
	}

	return &pb.GetCalendarSlotsResponse{
		Success: true,
		Data: &pb.CalendarSlotPage{
			Data: occurances,
			Next: next.Before(calendar.ExpireAt),
		},
	}, nil
}
