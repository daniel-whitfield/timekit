package timekit

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ErrBadDuration is returned by ParseGrant for a malformed grant string.
var ErrBadDuration = errors.New("timekit: invalid grant duration")

// ErrZeroTime is returned by Countdown when either of its time arguments is
// the zero time.
var ErrZeroTime = errors.New("timekit: zero time")

// ParseGrant parses a compact grant string such as "3M12D" or "1Y".
// Each of the units Y, M and D may appear at most once, in that order, and
// every value must be a positive integer. Surrounding whitespace and letter
// case are ignored.
func ParseGrant(s string) (years, months, days int, err error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, 0, 0, ErrBadDuration
	}
	i := 0
	for i < len(s) {
		if !unicode.IsDigit(rune(s[i])) {
			return 0, 0, 0, ErrBadDuration
		}
		j := i
		for j < len(s) && unicode.IsDigit(rune(s[j])) {
			j++
		}
		if j >= len(s) {
			return 0, 0, 0, ErrBadDuration
		}
		n, perr := strconv.Atoi(s[i:j])
		if perr != nil || n <= 0 {
			return 0, 0, 0, ErrBadDuration
		}
		unit := s[j]
		j++
		switch unit {
		case 'Y':
			if years > 0 || months > 0 || days > 0 {
				return 0, 0, 0, ErrBadDuration
			}
			years = n
		case 'M':
			if months > 0 || days > 0 {
				return 0, 0, 0, ErrBadDuration
			}
			months = n
		case 'D':
			if days > 0 {
				return 0, 0, 0, ErrBadDuration
			}
			days = n
		default:
			return 0, 0, 0, ErrBadDuration
		}
		i = j
	}
	if years == 0 && months == 0 && days == 0 {
		return 0, 0, 0, ErrBadDuration
	}
	return years, months, days, nil
}

// ParseExpiresIn reads an "HH:MM:SS" expiry value such as "00:15:00"
// (hours:minutes:seconds). The second result reports whether v was a valid,
// non-zero duration.
func ParseExpiresIn(v string) (time.Duration, bool) {
	parts := strings.Split(strings.TrimSpace(v), ":")
	if len(parts) != 3 {
		return 0, false
	}
	var total time.Duration
	for i, unit := range []time.Duration{time.Hour, time.Minute, time.Second} {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return 0, false
		}
		total += time.Duration(n) * unit
	}
	if total <= 0 {
		return 0, false
	}
	return total, true
}
