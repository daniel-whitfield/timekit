package timekit

import (
	"errors"
	"testing"
	"time"
)

func TestParseGrant(t *testing.T) {
	cases := []struct {
		in      string
		y, m, d int
		wantErr bool
	}{
		{in: "3M12D", m: 3, d: 12},
		{in: "1Y", y: 1},
		{in: " 1y2m ", y: 1, m: 2},
		{in: "5D", d: 5},
		{in: "", wantErr: true},
		{in: "abc", wantErr: true},
		{in: "3", wantErr: true},
		{in: "M3", wantErr: true},
		{in: "0D", wantErr: true},
		{in: "1D2D", wantErr: true},
		{in: "2M1Y", wantErr: true},
		{in: "3W", wantErr: true},
		{in: "1Y1M1D1D", wantErr: true},
	}
	for _, c := range cases {
		y, m, d, err := ParseGrant(c.in)
		if c.wantErr {
			if !errors.Is(err, ErrBadDuration) {
				t.Errorf("ParseGrant(%q) err = %v, want ErrBadDuration", c.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseGrant(%q) unexpected error: %v", c.in, err)
			continue
		}
		if y != c.y || m != c.m || d != c.d {
			t.Errorf("ParseGrant(%q) = %d,%d,%d, want %d,%d,%d", c.in, y, m, d, c.y, c.m, c.d)
		}
	}
}

func TestParseGrantRoundTrip(t *testing.T) {
	y, m, d := 2, 6, 15
	s := FormatGrant(y, m, d)
	gy, gm, gd, err := ParseGrant(s)
	if err != nil {
		t.Fatalf("ParseGrant(%q): %v", s, err)
	}
	if gy != y || gm != m || gd != d {
		t.Errorf("round trip %q gave %d,%d,%d, want %d,%d,%d", s, gy, gm, gd, y, m, d)
	}
}

func TestParseExpiresIn(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{in: "00:15:00", want: 15 * time.Minute, ok: true},
		{in: "01:30:00", want: 90 * time.Minute, ok: true},
		{in: " 00:00:30 ", want: 30 * time.Second, ok: true},
		{in: "00:00:00", ok: false},
		{in: "15:00", ok: false},
		{in: "abc", ok: false},
		{in: "00:ab:00", ok: false},
		{in: "00:-1:00", ok: false},
		{in: "", ok: false},
	}
	for _, c := range cases {
		got, ok := ParseExpiresIn(c.in)
		if ok != c.ok {
			t.Errorf("ParseExpiresIn(%q) ok = %v, want %v", c.in, ok, c.ok)
			continue
		}
		if ok && got != c.want {
			t.Errorf("ParseExpiresIn(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
