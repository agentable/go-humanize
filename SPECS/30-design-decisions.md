# Package design

The package owns English display strings for numeric values and durations.
Callers own locale selection, storage, and parsing of raw values.
[Formatting contract](20-api-specs.md)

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

## API boundary

The standard library is sufficient for the supported domains. Locale data,
calendar language, implicit clocks, and display parsers belong at the call
site or in a separate package. Keep the public surface at one operation per
formatting need, with distinct operations for decimal and IEC quantities.
Review new exports against a caller scenario and prove their behavior through
public tests and examples.

## Release scripts

`scripts/check_changes.sh` compares the latest local `v*` tag with `HEAD`
over its declared file set and exits zero for a release-relevant committed
change or when no tag exists. Uncommitted edits are outside the comparison.

`scripts/tag_release.sh X.Y.Z` requires `main`, captures its commit, and
creates one annotated tag at that commit. It atomically publishes the
captured commit and tag. If the push fails, preserve the local tag and retry
the same two explicit refs after resolving the rejection. The release tests
exercise the scripts with local bare remotes as part of `task test`.
