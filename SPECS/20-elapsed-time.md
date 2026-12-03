# Elapsed time



`Duration` writes at most two nonzero units in descending order using
`d`, `h`, `m`, `s`, `ms`, and `µs`. Use a fixed 24-hour day. Omit smaller
units after the second, attach any minus sign to the first quantity, and
return `0s` for magnitudes below one microsecond.

`Relative` returns `just now` below one second. Select the largest unit whose
inclusive threshold is reached and count complete units. The thresholds are
1 second, 60 seconds, 60 minutes, 24 hours, 7 days, 30 days, and 365 days.
Use 30-day months and 365-day years. A magnitude from 360 through 364 days
yields 12 months. Differences wider than `time.Duration` retain the full
fixed-year quotient. Both directions use the same count. Past targets render
as `N units ago` and future targets render as `in N units`.


Use `Duration` for a span such as transfer time and `Relative` for the position of an instant relative to another. Relative labels use elapsed time. Moving the same two instants between display time zones must preserve the label. Callers that need a local calendar date must calculate that date before choosing display text.
