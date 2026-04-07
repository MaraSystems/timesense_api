package utils

import (
	"fmt"
	"time"

	"github.com/MaraSystems/timesense/pb"
	"github.com/robfig/cron/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ParseTime(value int32) (hours int32, minutes int32) {
	hours = value / 60
	minutes = value % 60
	return
}

func ValidateDayTime(value int32) error {
	if value < 0 {
		return fmt.Errorf("time must be non-negative, got: %d", value)
	}

	hours, minutes := ParseTime(value)
	if hours > 24 {
		return fmt.Errorf("time must have atmost 24 hours, got: %d", hours)
	}

	if minutes > 60 {
		return fmt.Errorf("time must have atmost 60 minutes, got: %d", minutes)
	}

	return nil
}

func GetOccurrences(
	spec string,
	liveAt, expireAt time.Time,
	startTime, stopTime int32,
	slotDuration int32,
	bookedSpecs []string,
) (occurances []*pb.CalendarSlot, next time.Time, err error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(spec)
	if err != nil {
		err = status.Errorf(codes.Internal, "failed to parse calendar schedule: %s", err)
		return
	}

	duration := stopTime - startTime
	numDailySlots := duration / slotDuration
	next = schedule.Next(liveAt)

	for next.Before(expireAt) {
		for i := range numDailySlots {
			offset := i * slotDuration
			occurances = append(occurances, &pb.CalendarSlot{
				StartTime: startTime + offset,
				StopTime:  startTime + slotDuration + offset,
				Booked:    false,
				Date:      timestamppb.New(next),
			})
		}
		next = schedule.Next(next)
	}
	return
}
