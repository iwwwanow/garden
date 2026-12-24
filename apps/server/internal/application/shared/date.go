package shared

import "time"

// DateUTC truncates t to UTC midnight.
func DateUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// DateString formats a UTC date as YYYY-MM-DD.
func DateString(t time.Time) string {
	return DateUTC(t).Format("2006-01-02")
}
