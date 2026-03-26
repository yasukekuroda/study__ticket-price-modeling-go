package date

import "time"

// CinemaDate represents a date at the cinema
type CinemaDate struct {
	time.Time
}

// NewCinemaDate creates a new CinemaDate for the current time
func NewCinemaDate() *CinemaDate {
	return &CinemaDate{time.Now()}
}

// IsWeekday checks if the date is a weekday (Monday to Friday)
func (cd *CinemaDate) IsWeekday() bool {
	dayOfWeek := cd.Weekday()
	return dayOfWeek >= time.Monday && dayOfWeek <= time.Friday
}

// IsLateShow checks if the time is after 20:00 (8 PM)
func (cd *CinemaDate) IsLateShow() bool {
	return cd.Hour() >= 20
}

// IsCinemaDay checks if the date is the 1st of the month
func (cd *CinemaDate) IsCinemaDay() bool {
	return cd.Day() == 1
}
