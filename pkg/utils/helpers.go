package utils

import (
	"fmt"
	"time"
)

// ParseDuration parses duration string with default value
func ParseDuration(s string, defaultDuration time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultDuration
	}
	return d
}

// FormatDate formats time to YYYY-MM-DD
func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// ParseDate parses YYYY-MM-DD string to time
func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

// GetMonthIndexPattern returns elasticsearch index pattern for given year-month
func GetMonthIndexPattern(prefix string, year int, month int) string {
	return fmt.Sprintf("%s-%d-%02d", prefix, year, month)
}
