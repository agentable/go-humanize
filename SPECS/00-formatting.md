# Formatting display text

Callers keep typed quantities and times, then format them at the display
boundary. Each function returns an English string from its arguments. The
package uses the standard library and has no shared mutable state.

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


Choose display units at the point where a value enters a human-readable message. Keep typed values for sorting, arithmetic and storage. A formatted percentage or relative time deliberately discards information.

- [Quantities and counts](10-quantities.md) owns grouping, scale, suffixes and rounding.
- [Elapsed time](20-elapsed-time.md) owns interval decomposition, reference instants and direction.
- [Package design](30-design-decisions.md) owns the arithmetic and dependency boundaries.
