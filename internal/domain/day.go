package domain

import "time"

// Day is a calendar day of pacer, which starts at general.day_starts_at
// instead of midnight. Task 1.1 adds DayOf, Bounds and AddDays.
type Day struct {
	Y int
	M time.Month
	D int
}
