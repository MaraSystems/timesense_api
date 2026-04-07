package utils

import (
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

func CheckBooking(bookedSchedules []cron.Schedule, date time.Time, slotStart, slotStop int32) bool {
	for _, s := range bookedSchedules {
		// Get the next occurrence from just before midnight on the slot's date
		midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		bookedTime := s.Next(midnight.Add(-1 * time.Second))

		// Check if the booking is on the same date
		if bookedTime.Year() != date.Year() || bookedTime.Month() != date.Month() || bookedTime.Day() != date.Day() {
			continue
		}

		// Convert booking time to minutes from midnight
		bookedMinutes := int32(bookedTime.Hour()*60 + bookedTime.Minute())

		// Check if booking time falls within slot's time range
		if bookedMinutes >= slotStart && bookedMinutes < slotStop {
			return true
		}
	}
	return false
}

func DaysToSpec(days, months []int32, dayType string) string {
	var dayStrings []string
	for _, n := range days {
		dayStrings = append(dayStrings, strconv.Itoa(int(n)))
	}

	weekDaysSpec := "*"
	monthDaysSpec := "*"
	monthSpec := "*"

	if len(months) > 0 {
		var monthStrings []string
		for _, n := range months {
			monthStrings = append(monthStrings, strconv.Itoa(int(n)))
		}
		monthSpec = strings.Join(monthStrings, ",")
	}

	switch dayType {
	case "weekly":
		weekDaysSpec = strings.Join(dayStrings, ",")
	default:
		monthDaysSpec = strings.Join(dayStrings, ",")
	}

	return fmt.Sprintf("0 0 %s %s %s", monthDaysSpec, monthSpec, weekDaysSpec)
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

	// Parse all booked specs upfront
	bookedSchedules := make([]cron.Schedule, len(bookedSpecs))
	for i, bs := range bookedSpecs {
		bookedSchedules[i], err = parser.Parse(bs)
		if err != nil {
			err = status.Errorf(codes.Internal, "failed to parse booked spec: %s", err)
			return
		}
	}

	duration := stopTime - startTime
	numDailySlots := duration / slotDuration
	next = schedule.Next(liveAt)

	for next.Before(expireAt) {
		for i := range numDailySlots {
			offset := i * slotDuration
			slotStart := startTime + offset
			slotStop := startTime + slotDuration + offset

			booked := CheckBooking(bookedSchedules, next, slotStart, slotStop)
			occurances = append(occurances, &pb.CalendarSlot{
				StartTime: slotStart,
				StopTime:  slotStop,
				Booked:    booked,
				Date:      timestamppb.New(next),
			})
		}
		next = schedule.Next(next)
	}
	return
}
