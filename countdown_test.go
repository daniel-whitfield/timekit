package timekit

import (
	"errors"
	"testing"
	"time"
)

func TestCountdown(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		left  time.Duration
		wantN int
		wantU Unit
	}{
		{left: 30 * time.Second, wantN: 1, wantU: UnitMinute},
		{left: 90 * time.Minute, wantN: 2, wantU: UnitHour},
		{left: 23*time.Hour + 59*time.Minute, wantN: 23, wantU: UnitHour},
		{left: 24 * time.Hour, wantN: 1, wantU: UnitDay},
		{left: 25 * time.Hour, wantN: 2, wantU: UnitDay},
		{left: 30 * 24 * time.Hour, wantN: 30, wantU: UnitDay},
	}
	for _, c := range cases {
		n, u, err := Countdown(now.Add(c.left), now)
		if err != nil {
			t.Errorf("Countdown(+%v): %v", c.left, err)
			continue
		}
		if n != c.wantN || u != c.wantU {
			t.Errorf("Countdown(+%v) = %d %v, want %d %v", c.left, n, u, c.wantN, c.wantU)
		}
	}
}

func TestCountdownExpired(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	n, u, err := Countdown(now.Add(-time.Hour), now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 0 || u != UnitMinute {
		t.Errorf("expired countdown = %d %v, want 0 UnitMinute", n, u)
	}
	n, u, err = Countdown(now, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 0 || u != UnitMinute {
		t.Errorf("zero-left countdown = %d %v, want 0 UnitMinute", n, u)
	}
}

func TestUnitString(t *testing.T) {
	if UnitMinute.String() != "minute" || UnitHour.String() != "hour" || UnitDay.String() != "day" {
		t.Error("unexpected unit names")
	}
}

func TestIsExpired(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if IsExpired(now.Add(time.Hour), now) {
		t.Error("IsExpired(future) = true, want false")
	}
	if !IsExpired(now.Add(-time.Hour), now) {
		t.Error("IsExpired(past) = false, want true")
	}
	if !IsExpired(now, now) {
		t.Error("IsExpired(now, now) = false, want true")
	}
	if !IsExpired(time.Time{}, now) {
		t.Error("IsExpired(zero, now) = false, want true")
	}
}

func TestCountdownZeroTime(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if _, _, err := Countdown(time.Time{}, now); !errors.Is(err, ErrZeroTime) {
		t.Errorf("Countdown(zero, now) err = %v, want ErrZeroTime", err)
	}
	if _, _, err := Countdown(now, time.Time{}); !errors.Is(err, ErrZeroTime) {
		t.Errorf("Countdown(now, zero) err = %v, want ErrZeroTime", err)
	}
}
