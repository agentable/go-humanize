# Quantities and counts

## Byte sizes

`Bytes(1500)` returns `1.5 kB` using powers of 1000. `BinaryBytes(1536)`
returns `1.5 KiB` using powers of 1024. Keep the magnitude in integer form
when choosing a scale.

Return exact signed bytes below the scaling base. Decimal suffixes are
`kB`, `MB`, `GB`, `TB`, `PB`, `EB`. IEC suffixes are `KiB`, `MiB`,
`GiB`, `TiB`, `PiB`, `EiB`. Select the largest scale reached by the exact
integer magnitude. Scaled values below 10 round to one decimal, and values
from 10 round to integers. Ties round away from zero. A rounded value at the
next base promotes to the next available suffix. Omit trailing `.0`.

Sort and filter by the original byte count. For example, 999,500 bytes and
1,000,000 bytes both display as `1 MB`.

## Integers and counts

`Number` places commas every three digits from the right and preserves the
minus sign, including for `math.MinInt64`. `Ordinal` preserves the signed
decimal integer. Absolute endings 11 through 13 take `th`. Other endings 1,
2, and 3 take `st`, `nd`, and `rd`, with `th` for the rest.

`Count` uses the singular form for either sign of one and the plural form
for every other input. For a nonempty selected form, append one space and
the form verbatim. For an empty form, return the grouped integer alone.

## Percentages

Interpret the shortest round-trip decimal representation of the fraction as
the display input and round ties away from zero. Format to at most one
decimal, omitting trailing `.0`. The rounded absolute fixed-format percent
selects scientific notation at `1e6` and above. In scientific notation, round
the mantissa directly from the input to at most one decimal and carry into the
exponent when necessary. Finite inputs stay finite. Values that round to zero
render as `0%`. Special values render as `NaN%`, `+Inf%`, and `-Inf%`.
