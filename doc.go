// Package humanize formats numbers, byte counts, and times as English text.
//
// The functions are stateless and safe for concurrent use. Keep the original
// values for calculations, storage, and protocols. For example, [Percent]
// can display "100%" while an upload still has bytes left to send.
//
// # API
//
//   - [Bytes] formats with decimal units (kB, MB, GB, ...).
//   - [BinaryBytes] formats with IEC binary units (KiB, MiB, GiB, ...).
//   - [Number] formats integers with comma separators.
//   - [Percent] displays a fraction such as 0.333 as "33.3%".
//   - [Duration] shows up to two nonzero units, as in "1h 30m".
//   - [Relative] formats a target time relative to a reference time.
//   - [Ordinal] adds an English ordinal suffix, as in "1st" or "23rd".
//   - [Count] pairs a grouped integer with the supplied singular or plural form.
//
// # Relative time cutovers
//
// [Relative] measures elapsed time in fixed units. A day is 24 hours, a month
// is 30 days, and a year is 365 days.
//
//	|diff| < 1s        just now
//	[1s,   60s)        N seconds ago / in N seconds
//	[60s,  60m)        N minutes ago / in N minutes
//	[60m,  24h)        N hours ago   / in N hours
//	[24h,   7d)        N days ago    / in N days
//	[7d,   30d)        N weeks ago   / in N weeks
//	[30d, 365d)        N months ago  / in N months
//	>= 365d            N years ago   / in N years
package humanize
