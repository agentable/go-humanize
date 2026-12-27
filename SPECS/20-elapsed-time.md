# Elapsed time

Use `Duration` for a span such as a transfer time. Use `Relative` to describe
when an event happened or will happen relative to a reference instant.

## Duration

`Duration` writes at most two nonzero units in descending order using
`d`, `h`, `m`, `s`, `ms`, and `µs`. Use a fixed 24-hour day. Omit smaller
units after the second, attach any minus sign to the first quantity, and
return `0s` for magnitudes below one microsecond.

## Relative time

`Relative(target, ref)` treats the zero time as an instant. It returns
`just now` below one second. Select the largest unit whose
inclusive threshold is reached and count complete units. The thresholds are
1 second, 60 seconds, 60 minutes, 24 hours, 7 days, 30 days, and 365 days.
Use 30-day months and 365-day years. A magnitude from 360 through 364 days
yields 12 months. Differences wider than `time.Duration` retain the full
fixed-year quotient. Both directions use the same ungrouped count. Past
targets render as `N units ago` and future targets as `in N units`.

For fixed instants, changing the display time zone of either input preserves
the label. `Relative` follows Go's `Time.Sub` and uses monotonic readings
when both inputs have them. `Time.In`, `Time.Local`, and `Time.UTC` remove
those readings, so a clock adjustment can change the measured interval.

Use one reference instant for every item on a page. When the UTC offset
changes, consecutive local noons can be 23 or 25 hours apart. For a label
such as “tomorrow”, compare dates in the user's time zone.
