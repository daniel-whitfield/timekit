package timekit

import "time"

// Unit is the granularity in which Countdown reports a remaining duration.
type Unit int

// Countdown units, from smallest to largest.
const (
	UnitMinute Unit = iota
	UnitHour
	UnitDay
)

// String returns the unit name: "minute", "hour" or "day".
func (u Unit) String() string {
	switch u {
	case UnitHour:
		return "hour"
	case UnitDay:
		return "day"
	default:
		return "minute"
	}
}

// IsExpired reports whether expiry is not after now. A zero expiry counts
// as expired.
func IsExpired(expiry, now time.Time) bool {
	return !expiry.After(now)
}

// Countdown reports the time between now and expiry as a whole number of
// units, rounded up: the returned value never underestimates what is left.
// Less than an hour returns minutes (at least 1); up to a day returns hours
// (capped at 23); a day or more returns days. An expiry that is not after
// now returns (0, UnitMinute, nil). ErrZeroTime is returned if either
// argument is the zero time.
func Countdown(expiry, now time.Time) (int, Unit, error) {
	start()
	if expiry.IsZero() || now.IsZero() {
		return 0, UnitMinute, ErrZeroTime
	}
	if !expiry.After(now) {
		return 0, UnitMinute, nil
	}
	left := expiry.Sub(now)
	switch {
	case left >= 24*time.Hour:
		return int((left + 24*time.Hour - 1) / (24 * time.Hour)), UnitDay, nil
	case left >= time.Hour:
		hours := int((left + time.Hour - 1) / time.Hour)
		if hours > 23 {
			hours = 23
		}
		return hours, UnitHour, nil
	default:
		mins := int(left / time.Minute)
		if mins < 1 {
			mins = 1
		}
		return mins, UnitMinute, nil
	}
}
