package humanize

import (
	"math"
	"strconv"
	"time"
)

const relativeYearSeconds = 365 * 24 * 60 * 60

// Relative describes target relative to ref as "N units ago" or "in N units".
// It counts whole units using 30-day months and 365-day years, so intervals
// of 360 to 364 days yield 12 months. Differences under a second return "just now".
//
// For both target and ref, the zero value of [time.Time] means midnight UTC
// on January 1 of year 1. Check for missing times before calling Relative.
//
// Like [time.Time.Sub], Relative uses the monotonic clock when both times
// have a monotonic reading.
func Relative(target, ref time.Time) string {
	future := target.After(ref)
	earlier, later := target, ref
	if future {
		earlier, later = ref, target
	}

	diff := later.Sub(earlier)
	if diff < time.Second {
		return "just now"
	}

	const (
		minute = 60 * time.Second
		hour   = 60 * minute
		day    = 24 * hour
		week   = 7 * day
		month  = 30 * day
		year   = relativeYearSeconds * time.Second
	)

	var value int64
	var unit string
	switch {
	case diff == time.Duration(math.MaxInt64):
		value = relativeYears(earlier, later)
		unit = "year"
	case diff < minute:
		value = int64(diff / time.Second)
		unit = "second"
	case diff < hour:
		value = int64(diff / minute)
		unit = "minute"
	case diff < day:
		value = int64(diff / hour)
		unit = "hour"
	case diff < week:
		value = int64(diff / day)
		unit = "day"
	case diff < month:
		value = int64(diff / week)
		unit = "week"
	case diff < year:
		value = int64(diff / month)
		unit = "month"
	default:
		value = int64(diff / year)
		unit = "year"
	}

	unit = countForm(value, unit, unit+"s")
	valueStr := strconv.FormatInt(value, 10)
	if future {
		return "in " + valueStr + " " + unit
	}
	return valueStr + " " + unit + " ago"
}

func relativeYears(earlier, later time.Time) int64 {
	// The ordered times are less than 2^64 seconds apart, so the difference
	// is exact even when a Unix timestamp wraps.
	seconds := uint64(later.Unix()) - uint64(earlier.Unix()) //nolint:gosec // Subtract modulo 2^64 by design.
	if later.Nanosecond() < earlier.Nanosecond() {
		seconds--
	}
	return int64(seconds / relativeYearSeconds) //nolint:gosec // Even MaxUint64 seconds is less than 2^40 years.
}
