package utils

import (
	"fmt"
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
