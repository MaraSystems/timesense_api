package utils

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/robfig/cron/v3"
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

func SpecToSchedule(spec string) (cron.Schedule, error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(spec)
	if err != nil {
		err = fmt.Errorf("failed to parse booked spec: %s", err)
		return nil, err
	}
	return schedule, nil
}
