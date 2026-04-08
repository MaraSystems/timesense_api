package utils

import (
	"time"

	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/robfig/cron/v3"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func IsBooked(s cron.Schedule, date time.Time, slotStart, slotStop int32) bool {
	// Get the next occurrence from just before midnight on the slot's date
	midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	bookedTime := s.Next(midnight.Add(-1 * time.Second))

	// Check if the booking is on the same date
	if bookedTime.Year() != date.Year() || bookedTime.Month() != date.Month() || bookedTime.Day() != date.Day() {
		return false
	}

	// Convert booking time to minutes from midnight
	bookedMinutes := int32(bookedTime.Hour()*60 + bookedTime.Minute())

	// Check if booking time falls within slot's time range
	if bookedMinutes >= slotStart && bookedMinutes < slotStop {
		return true
	}

	return false
}

func CheckBooking(bookedSchedules []cron.Schedule, date time.Time, slotStart, slotStop int32) bool {
	for _, s := range bookedSchedules {
		booked := IsBooked(s, date, slotStart, slotStop)
		if booked {
			return true
		}
	}
	return false
}

func GetOccurrences(
	spec string,
	liveAt, expireAt time.Time,
	startTime, stopTime int32,
	slotDuration int32,
	bookedSpecs []string,
) (occurances []*timesensev1.CalendarSlot, next time.Time, err error) {
	schedule, err := SpecToSchedule(spec)
	if err != nil {
		return
	}

	// Parse all booked specs upfront
	bookedSchedules := make([]cron.Schedule, len(bookedSpecs))
	for i, bs := range bookedSpecs {
		bookedSchedules[i], err = SpecToSchedule(bs)
		if err != nil {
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
			occurances = append(occurances, &timesensev1.CalendarSlot{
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

func GetOccurrenceOverlaps(
	spec string,
	liveAt, expireAt time.Time,
	startTime, stopTime int32,
	slotDuration int32,
	bookedSpecs []string,
	overlapSpec string,
) (overlaps []*timesensev1.CalendarSlot, err error) {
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
