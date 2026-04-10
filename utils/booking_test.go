package utils

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/require"
)

func TestParseTime(t *testing.T) {
	hours, minutes := ParseTime(9 * 60)
	require.Equal(t, int(hours), 9)
	require.Equal(t, int(minutes), 0)
}

func TestValidateDayTime(t *testing.T) {
	err := ValidateDayTime(9 * 60)
	require.NoError(t, err)

	err = ValidateDayTime(-20)
	require.EqualError(t, err, errors.New("time must be non-negative, got: -20").Error())

	err = ValidateDayTime(25 * 60)
	require.EqualError(t, err, errors.New("time must have atmost 24 hours, got: 25").Error())
}

func TestSpec(t *testing.T) {
	spec := NewSpec(0, 0, []int32{6}, []int32{4}, "weekly")
	require.Equal(t, spec, "0 0 * 4 6")

	spec = NewSpec(0, 0, []int32{9, 10, 20}, []int32{}, "")
	require.Equal(t, spec, "0 0 9,10,20 * *")
}

func TestSpectToSchedule(t *testing.T) {
	schedule, err := SpecToSchedule("0 0 * 4 9")
	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "failed to parse booked spec"))
	require.Empty(t, schedule)

	schedule, err = SpecToSchedule("0 0 * 4 6")
	require.NoError(t, err)
	require.NotEmpty(t, schedule)
}

func TestGetOccurrences(t *testing.T) {
	startTime := int32(9 * 60)
	stopTime := int32(17 * 60)
	liveAt := time.Date(2000, 4, 1, 0, 0, 0, 0, time.UTC)
	expireAt := time.Date(2000, 5, 1, 0, 0, 0, 0, time.UTC)

	occurrences, next, err := GetOccurrences("0 0 9 * 10", liveAt, expireAt, startTime, stopTime, 30, map[int64]string{})
	require.Error(t, err)
	require.Empty(t, occurrences)
	require.Empty(t, next)

	bookings := map[int64]string{1: "0 13 9 4 *", 2: "0 10 9 4 *"}
	occurrences, next, err = GetOccurrences("0 0 9 * *", liveAt, expireAt, startTime, stopTime, 30, bookings)
	require.NoError(t, err)
}

func TestSpectSlots(t *testing.T) {
	startTime := int32(9 * 60)
	stopTime := int32(17 * 60)
	liveAt := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	expireAt := time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)

	slots, err := SpecSlots("0 0 * 4 9", startTime, stopTime, liveAt, expireAt)
	require.Error(t, err)
	require.Empty(t, slots)

	slots, err = SpecSlots("0 0 * 4 *", startTime, stopTime, liveAt, expireAt)
	require.NoError(t, err)
	require.Empty(t, slots)

	slots, err = SpecSlots("0 0 9 * *", startTime, stopTime, liveAt, expireAt)
	require.NoError(t, err)
	require.Len(t, slots, 1)

	slots, err = SpecSlots("0 0 9,20,21,22,23 * *", startTime, stopTime, liveAt, expireAt)
	require.NoError(t, err)
	require.Len(t, slots, 5)
}

func TestAvailableSpectSlots(t *testing.T) {
	startTime := int32(9 * 60)
	stopTime := int32(17 * 60)
	liveAt := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	expireAt := time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)

	slots, err := AvailableSlots("0 0 * 4 9", startTime, stopTime, liveAt, expireAt, 30)
	require.Error(t, err)
	require.Empty(t, slots)

	slots, err = AvailableSlots("0 0 * 4 *", startTime, stopTime, liveAt, expireAt, 30)
	require.NoError(t, err)
	require.Empty(t, slots)

	slots, err = AvailableSlots("0 0 9 * *", startTime, stopTime, liveAt, expireAt, 60)
	require.NoError(t, err)
	require.Len(t, slots, 8)

	slots, err = AvailableSlots("0 0 9,20,21,22,23 * *", startTime, stopTime, liveAt, expireAt, 30)
	require.NoError(t, err)
	require.Len(t, slots, 80)
}
