# Package design

The package owns English display strings for numeric values and durations.
Callers own locale selection, storage, and parsing of raw values.
[Formatting contract](00-formatting.md)

## Domain ownership

One package exposes stateless functions. `bytes.go` owns shared scale
arithmetic for decimal and IEC units. `percent.go` owns decimal digit rounding.
`duration.go` owns compact unit decomposition, and `relative.go` owns elapsed
magnitude and direction. `number.go` and `ordinal.go` own integer display.
`count.go` composes grouped numbers with explicit noun forms.

Bytes use integer quotient and remainder to preserve one-byte distinctions
near half-points across the full signed range. Percentages round the shortest
decimal input directly so binary scaling and intermediate rounding cannot
shift the result across a display boundary. Duration and relative time apply
different elapsed-unit rules and keep those independently testable.

When `Time.Sub` reaches the maximum duration, `Relative` computes the
elapsed seconds from the ordered instants. Unsigned subtraction cancels
the common epoch offset even when a signed Unix timestamp wraps. If the
later instant has a smaller nanosecond field, borrow one second before
counting complete 365-day years.

## API boundary

The standard library is sufficient for the supported domains. Locale data,
calendar language, implicit clocks, and display parsers belong at the call
site or in a separate package. Keep the public surface at one operation per
formatting need, with distinct operations for decimal and IEC quantities.
Review new exports against a caller scenario and state the exact output at the input boundaries.
