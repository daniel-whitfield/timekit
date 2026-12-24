package timekit

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrNegativeDuration is returned by FormatClock for a negative duration.
var ErrNegativeDuration = errors.New("timekit: negative duration")

// HumanDuration formats d as a short human-readable duration such as
// "45s", "7m" or "2h 5m". Values below an hour are shown in whole minutes
// (rounded); longer values as hours and remaining minutes.
func HumanDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Round(time.Minute).Minutes()))
	}
	d = d.Round(time.Minute)
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}

// FormatClock renders d as "HH:MM:SS" with the total elapsed hours, for
// example 26h 5m 9s as "26:05:09". Sub-second values are truncated. It
// returns ErrNegativeDuration for negative durations.
func FormatClock(d time.Duration) (string, error) {
	if d < 0 {
		return "", ErrNegativeDuration
	}
	total := int64(d / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", total/3600, (total/60)%60, total%60), nil
}

// FormatGrant renders a grant as a compact string such as "1Y2M" or "3M12D".
// Zero components are omitted; an all-zero grant renders as an empty string.
func FormatGrant(years, months, days int) string {
	var b strings.Builder
	if years > 0 {
		fmt.Fprintf(&b, "%dY", years)
	}
	if months > 0 {
		fmt.Fprintf(&b, "%dM", months)
	}
	if days > 0 {
		fmt.Fprintf(&b, "%dD", days)
	}
	return b.String()
}
