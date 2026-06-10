package utils

import (
	"fmt"
	"strings"
	"time"
)

const MonthLayout = "01-2006"

func ParseMonth(value string, fieldName string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("%s is required", fieldName)
	}

	parsed, err := time.Parse(MonthLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s format, expected MM-YYYY", fieldName)
	}

	return parsed, nil
}

func FormatMonth(value time.Time) string {
	return value.Format(MonthLayout)
}

func ActiveMonthsInPeriod(start time.Time, end *time.Time, from time.Time, to time.Time) int {
	activeFrom := maxMonth(start, from)
	activeTo := to
	if end != nil {
		activeTo = minMonth(*end, to)
	}

	if activeTo.Before(activeFrom) {
		return 0
	}

	years := activeTo.Year() - activeFrom.Year()
	months := int(activeTo.Month()) - int(activeFrom.Month())

	return years*12 + months + 1
}

func maxMonth(a time.Time, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}

func minMonth(a time.Time, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}

	return b
}
