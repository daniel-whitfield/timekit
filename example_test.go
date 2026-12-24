package timekit_test

import (
	"fmt"
	"time"

	"github.com/daniel-whitfield/timekit"
)

func ExampleCountdown() {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	n, unit, _ := timekit.Countdown(now.Add(50*time.Hour), now)
	fmt.Println(n, unit)
	// Output:
	// 3 day
}

func ExampleFormatClock() {
	clock, _ := timekit.FormatClock(90 * time.Minute)
	fmt.Println(clock)
	// Output:
	// 01:30:00
}
