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

// Duration displays up to two nonzero units, largest first, and discards any
// remainder. For example, 1h30m45s becomes "1h 30m" and 1h1s becomes "1h 1s".
// A day is 24 hours. Subsecond units are ms and µs.
// Duration preserves the sign unless the magnitude is below one microsecond,
// in which case it returns "0s".
func Duration(d time.Duration) string {
	remaining := d.Abs()
	if remaining < time.Microsecond {
		return "0s"
	}

	buf := make([]byte, 0, 16)
	if d < 0 {
		buf = append(buf, '-')
	}

	parts := 0
	for _, u := range durationUnits() {
		if remaining < u.size {
			continue
		}

		if parts > 0 {
			buf = append(buf, ' ')
		}
		buf = strconv.AppendInt(buf, int64(remaining/u.size), 10)
		buf = append(buf, u.name...)
		remaining %= u.size
		parts++
		if parts == 2 || remaining < time.Microsecond {
			break
		}
	}
	return string(buf)
}
