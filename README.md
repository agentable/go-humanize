# Go Humanize

Turn byte counts, times, and numbers into English text like
`1,234 files · 1.5 MB · 2 hours ago`. Go Humanize uses only the standard library.

## Install

Use the Go version specified in [go.mod](go.mod) or later.

```sh
go get github.com/agentable/go-humanize
```

## Show an upload summary

Pass the completion time and the time you render the summary to `Relative`.
Using a fixed reference time makes the result reproducible.
If the upload has no recorded completion time, omit the relative time.
`Relative` treats `time.Time{}` as January 1 of year 1.

```go
package main

import (
	"fmt"
	"time"

	"github.com/agentable/go-humanize"
)

func main() {
	renderedAt := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	finishedAt := renderedAt.Add(-2 * time.Hour)

	fmt.Printf("%s · %s · %s\n",
		humanize.Count(1234, "file", "files"),
		humanize.Bytes(1_500_000),
		humanize.Relative(finishedAt, renderedAt),
	)
	// 1,234 files · 1.5 MB · 2 hours ago
}
```

## Show upload progress

If your uploader reports a negative number of bytes sent, show
“Progress unknown” before calculating a percentage or a difference.

Compare the original byte counts before formatting the difference. If the total
is unknown or zero, show only the bytes sent.

With an estimate of 1,000,000 bytes, the [progress example](example_test.go)
shows `1 MB of 1 MB (100%)` for all three cases. Only the byte difference changes.

| Bytes sent | Second line |
| ---: | --- |
| 999,500 | `500 B remaining` |
| 1,000,000 | `0 B remaining` |
| 1,000,001 | `1 B over estimate` |

Let the uploader confirm completion, even when the remaining count is zero.

## Choose a formatter

| Display | Call | Result |
| --- | --- | --- |
| Decimal size (base 1000) | `Bytes(1500)` | `1.5 kB` |
| Binary size (base 1024) | `BinaryBytes(1536)` | `1.5 KiB` |
| Elapsed time | `Duration(90 * time.Minute)` | `1h 30m` |
| Time until an event | `Relative(renderedAt.Add(2*time.Hour), renderedAt)` | `in 2 hours` |
| Grouped integer | `Number(-1234567)` | `-1,234,567` |
| Position | `Ordinal(23)` | `23rd` |
| Fraction complete | `Percent(0.333)` | `33.3%` |
| Count with both noun forms | `Count(-1, "file", "files")` | `-1 file` |

Keep the original values for calculations, storage, and protocols.
`Duration` displays spans shorter than a microsecond as `0s`.
For spans that may exceed the range of `time.Duration` (about 292 years),
pass both times to `Relative`. `Time.Sub` clamps the difference to that range.
See [rounding rules](SPECS/10-quantities.md) and
[time thresholds](SPECS/20-elapsed-time.md).

## Development

Run `task test` in this module. See the [contributor guide](Agents.md) for
the full verification workflow.

## License

Agentable Commercial License. [License terms](LICENSE)
