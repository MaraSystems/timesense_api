package utils

import (
	"fmt"
	"time"
)

func ValidateDayTime(value int32) error {
	if value < 0 {
		return fmt.Errorf("time must be non-negative, got: %d", value)
	}

	hours := time.Duration(value) / time.Hour
	if hours > 24 {
		return fmt.Errorf("time must have atmost 24 hours, got: %d", hours)
	}

	minutes := time.Duration(value) % time.Hour
	if minutes > time.Minute {
		return fmt.Errorf("time must have atmost 60 minutes, got: %d", minutes)
	}

	return nil
}
