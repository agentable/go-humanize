# Formatting contract

Callers keep typed quantities and times, then format them at the display
boundary. Each function returns an English string from its arguments. The
package uses the standard library and has no shared mutable state. [Design](30-design-decisions.md)

## Terms

- **Magnitude** is the absolute input value before its sign is restored.
- **Reference time** is the caller-selected instant against which a target
  instant is described.
- **Complete unit** is a whole elapsed unit. Relative formatting discards any
  remainder after unit selection.

## Public surface

| Function | Input | Result |
| --- | --- | --- |
| `Bytes` | `int64` byte count | Decimal byte size |
| `BinaryBytes` | `int64` byte count | IEC binary byte size |
| `Number` | `int64` | Comma-separated decimal integer |
| `Percent` | `float64` fraction | Percentage |
| `Duration` | `time.Duration` | Up to two compact time units |
| `Relative` | `target, ref time.Time` | Target position relative to the reference instant |
| `Ordinal` | `int64` | Decimal integer with English ordinal suffix |
| `Count` | `count int64, singular, plural string` | Grouped integer and caller-provided noun form |

### Byte sizes

Return exact signed bytes below the scaling base. Decimal suffixes are
`kB`, `MB`, `GB`, `TB`, `PB`, `EB`. IEC suffixes are `KiB`, `MiB`,
`GiB`, `TiB`, `PiB`, `EiB`. Select the largest scale reached by the exact
integer magnitude. Scaled values below 10 round to one decimal, and values
from 10 round to integers. Ties round away from zero. A rounded value at the
next base promotes to the next available suffix. Omit trailing `.0`.

### Integers and counts

`Number` places commas every three digits from the right and preserves the
minus sign, including for `math.MinInt64`. `Ordinal` preserves the signed
decimal integer. Absolute endings 11 through 13 take `th`. Other endings 1,
2, and 3 take `st`, `nd`, and `rd`, with `th` for the rest.

`Count` uses the singular form for either sign of one and the plural form
for every other input. For a nonempty selected form, append one space and
the form verbatim. For an empty form, return the grouped integer alone.

### Percentages

Interpret the shortest round-trip decimal representation of the fraction as
the display input and round ties away from zero. Format to at most one
decimal, omitting trailing `.0`. The rounded absolute fixed-format percent
selects scientific notation at `1e6` and above. In scientific notation, round
the mantissa directly from the input to at most one decimal and carry into the
exponent when necessary. Finite inputs stay finite. Values that round to zero
render as `0%`. Special values render as `NaN%`, `+Inf%`, and `-Inf%`.

### Time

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

## Verification

Run `task test` from the repository root. The byte, percent, and relative
tests exercise positive and negative boundary cases, the full integer and
finite float ranges where relevant, notation and unit carry, and fixed-year
differences wider than `time.Duration`. Number, ordinal, duration, and count
tests cover their sign, grouping, suffix, and empty-form rules. Go examples
exercise all eight entry points.
