package humanize

import (
	"strconv"
	"time"
)

type durationUnit struct {
	name string
	size time.Duration
}

type durationUnitSet [6]durationUnit

func durationUnits() durationUnitSet {
	return durationUnitSet{
		{name: "d", size: 24 * time.Hour},
		{name: "h", size: time.Hour},
		{name: "m", size: time.Minute},
		{name: "s", size: time.Second},
		{name: "ms", size: time.Millisecond},
		{name: "µs", size: time.Microsecond},
	}
}

// Duration formats d with up to two nonzero units, largest first, as in
// "1h 30m" or "2d 5h". A day is 24 hours. Subsecond units are ms and µs.
// Duration preserves the sign unless the magnitude is below one microsecond,
// in which case it returns "0s".
func Duration(d time.Duration) string {
	if d == 0 {
		return "0s"
	}

	neg := d < 0
	result := ""
	partsCount := 0
	remaining := d.Abs()

	for _, u := range durationUnits() {
		if remaining < u.size {
			continue
		}

		count := remaining / u.size
		part := strconv.FormatInt(int64(count), 10) + u.name
		if result == "" {
			result = part
		} else {
			result += " " + part
		}
		partsCount++
		if partsCount == 2 {
			break
		}
		remaining -= count * u.size
	}

	if result == "" {
		return "0s"
	}
	if neg {
		return "-" + result
	}
	return result
}
