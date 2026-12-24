# timekit

Small Go utilities for working with durations and expiry values: parsing,
human-readable formatting, boundary rounding and countdowns.

## Install

```
go get github.com/daniel-whitfield/timekit
```

## Usage

```go
package main

import (
	"fmt"
	"time"

	"github.com/daniel-whitfield/timekit"
)

func main() {
	now := time.Now()
	expiry := now.Add(50 * time.Hour)

	n, unit, err := timekit.Countdown(expiry, now)
	if err == nil {
		fmt.Println(n, unit) // 3 day
	}

	fmt.Println(timekit.HumanDuration(2*time.Hour + 5*time.Minute)) // 2h 5m

	clock, _ := timekit.FormatClock(90 * time.Minute)
	fmt.Println(clock) // 01:30:00

	years, months, days, _ := timekit.ParseGrant("1Y2M")
	fmt.Println(timekit.FormatGrant(years, months, days)) // 1Y2M

	if d, ok := timekit.ParseExpiresIn("00:15:00"); ok {
		fmt.Println(timekit.IsExpired(now.Add(d), now)) // false
	}
}
```

## API

- `HumanDuration` — short human-readable duration ("45s", "7m", "2h 5m").
- `FormatClock` — "HH:MM:SS" clock formatting.
- `FormatGrant` / `ParseGrant` — compact grant strings ("1Y2M", "3M12D").
- `ParseExpiresIn` — parse "HH:MM:SS" expiry values.
- `Countdown` / `IsExpired` — remaining-time reporting and expiry checks.

## License

MIT — see [LICENSE](LICENSE).