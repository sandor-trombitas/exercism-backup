package booking

import (
	"time"
)

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	layout := "1/2/2006 15:04:05"
	result, _ := time.Parse(layout, date)
	return result
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	layout := "January 2, 2006 15:04:05"
	date_compare, _ := time.Parse(layout, date)
	return date_compare.Before(time.Now())
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	layout := "Monday, January 2, 2006 15:04:05"
	date_compare, _ := time.Parse(layout, date)
	hour := date_compare.Hour()
	return hour >= 12 && hour < 18
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	date_compare := Schedule(date)
	return "You have an appointment on " + date_compare.Format("Monday, January 2, 2006, at 15:04") + "."
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	date := time.Date(time.Now().Year(), time.September, 15, 0, 0, 0, 0, time.UTC)
	return date
}
