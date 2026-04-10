package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/robfig/cron/v3"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ParseTime converts a time value in minutes from midnight to hours and minutes.
func ParseTime(value int32) (hours int32, minutes int32) {
	hours = value / 60
	minutes = value % 60
	return
}

// ValidateDayTime validates that a time value in minutes is within valid bounds.
// It ensures the time is non-negative and doesn't exceed 24 hours.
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

// NewSpec creates a cron specification string from time components.
// The dayType parameter determines if days are interpreted as weekdays or month days.
func NewSpec(minute int32, hour int32, days, months []int32, dayType string) string {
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

	return fmt.Sprintf("%d %d %s %s %s", minute, hour, monthDaysSpec, monthSpec, weekDaysSpec)
}

// SpecToSchedule parses a cron specification string into a Schedule object.
func SpecToSchedule(spec string) (cron.Schedule, error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(spec)
	if err != nil {
		err = fmt.Errorf("failed to parse booked spec: %s", err)
		return nil, err
	}
	return schedule, nil
}

// IsBooked checks if a schedule has an occurrence on the given date
// within the specified time slot range.
func IsBooked(s cron.Schedule, date time.Time, slotStart, slotStop int32) bool {
	// Get the next occurrence from just before midnight on the slot's date
	midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	nextBookedDay := s.Next(midnight.Add(-1 * time.Second))

	// Check if the booking is on the same date
	if nextBookedDay.Year() != date.Year() || nextBookedDay.Month() != date.Month() || nextBookedDay.Day() != date.Day() {
		return false
	}

	// Convert booking time to minutes from midnight
	bookedMinutes := int32(nextBookedDay.Hour()*60 + nextBookedDay.Minute())

	// Check if booking time falls within slot's time range
	if bookedMinutes >= slotStart && bookedMinutes < slotStop {
		return true
	}

	return false
}

// CheckBooking checks if any of the booked schedules have an occurrence
// on the given date within the specified time slot range.
func CheckBooking(bookedSchedules []cron.Schedule, date time.Time, slotStart, slotStop int32) bool {
	for _, s := range bookedSchedules {
		booked := IsBooked(s, date, slotStart, slotStop)
		if booked {
			return true
		}
	}
	return false
}

// GetOccurrences generates all time slot occurrences for a schedule within a date range.
// It marks slots as booked if they overlap with any of the provided booked specifications.
func GetOccurrences(
	spec string,
	liveAt, expireAt time.Time,
	startTime, stopTime int32,
	slotDuration int32,
	bookedSpecs map[int64]string,
) (occurances []*timesensev1.Slot, next time.Time, err error) {
	schedule, err := SpecToSchedule(spec)
	if err != nil {
		return
	}

	// Parse all booked specs upfront
	bookedSchedules := make([]cron.Schedule, 0, len(bookedSpecs))
	for _, bs := range bookedSpecs {
		s, err := SpecToSchedule(bs)
		if err != nil {
			return nil, next, err
		}
		bookedSchedules = append(bookedSchedules, s)
	}

	duration := stopTime - startTime
	numDailySlots := duration / slotDuration
	midnight := time.Date(liveAt.Year(), liveAt.Month(), liveAt.Day(), 0, 0, 0, 0, liveAt.Location())
	next = schedule.Next(midnight.Add(-1 * time.Second))

	for next.Before(expireAt) {
		for i := range numDailySlots {
			offset := i * slotDuration
			slotStart := startTime + offset
			slotStop := startTime + slotDuration + offset

			booked := CheckBooking(bookedSchedules, next, slotStart, slotStop)
			occurances = append(occurances, &timesensev1.Slot{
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

// GetOccurrenceOverlaps finds all occurrences that overlap with the given overlap specification.
// It returns a list of slots where the overlap schedule intersects with the base schedule.
func GetOccurrenceOverlaps(
	spec string,
	liveAt, expireAt time.Time,
	startTime, stopTime int32,
	slotDuration int32,
	bookedSpecs map[int64]string,
	overlapSpec string,
) (overlaps []*timesensev1.Slot, err error) {
	occurrences, _, err := GetOccurrences(spec, liveAt, expireAt, startTime, stopTime, slotDuration, bookedSpecs)
	if err != nil {
		return
	}

	overlapSchedule, err := SpecToSchedule(overlapSpec)
	if err != nil {
		return
	}

	for _, slot := range occurrences {
		if IsBooked(overlapSchedule, slot.Date.AsTime(), slot.StartTime, slot.StopTime) {
			overlaps = append(overlaps, slot)
		}
	}

	return
}

// SpecSlots generates a list of slot identifiers for a schedule within a date range.
// Each slot is represented as a "startUnix-endUnix" string.
func SpecSlots(spec string, startTime, stopTime int32, liveAt, expireAt time.Time) ([]string, error) {
	schedule, err := SpecToSchedule(spec)
	if err != nil {
		return nil, err
	}

	midnight := time.Date(liveAt.Year(), liveAt.Month(), liveAt.Day(), 0, 0, 0, 0, liveAt.Location())
	next := schedule.Next(midnight)
	slots := []string{}

	for next.Before(expireAt) {
		date := next.Unix()
		slots = append(slots, fmt.Sprintf("%d-%d", date+int64(startTime), date+int64(stopTime)))
		next = schedule.Next(next)
	}

	return slots, nil
}

// AvailableSlots generates all available slot identifiers for a schedule within a date range,
// accounting for daily slots based on the slot duration.
func AvailableSlots(spec string, startTime, stopTime int32, liveAt, expireAt time.Time, slotDuration int32) ([]string, error) {
	duration := stopTime - startTime
	numDailySlots := duration / slotDuration
	slots := []string{}

	for i := range numDailySlots {
		offset := i * startTime
		startT := offset + startTime
		stopT := offset + stopTime

		s, err := SpecSlots(spec, startT, stopT, liveAt, expireAt)
		if err != nil {
			return nil, err
		}
		slots = append(slots, s...)
	}

	return slots, nil
}
