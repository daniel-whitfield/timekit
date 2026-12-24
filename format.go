package timekit

import (
	"fmt"
	"strings"
	"time"
)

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
