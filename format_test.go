package timekit

import (
	"testing"
	"time"
)

func TestHumanDuration(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{45 * time.Second, "45s"},
		{90 * time.Second, "2m"},
		{7 * time.Minute, "7m"},
		{59 * time.Minute, "59m"},
		{2*time.Hour + 5*time.Minute, "2h 5m"},
		{30 * time.Hour, "30h 0m"},
		{0, "0s"},
	}
	for _, c := range cases {
		if got := HumanDuration(c.in); got != c.want {
			t.Errorf("HumanDuration(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatGrant(t *testing.T) {
	cases := []struct {
		y, m, d int
		want    string
	}{
		{0, 0, 0, ""},
		{0, 3, 12, "3M12D"},
		{1, 0, 0, "1Y"},
		{1, 2, 0, "1Y2M"},
		{0, 0, 5, "5D"},
	}
	for _, c := range cases {
		if got := FormatGrant(c.y, c.m, c.d); got != c.want {
			t.Errorf("FormatGrant(%d, %d, %d) = %q, want %q", c.y, c.m, c.d, got, c.want)
		}
	}
}
