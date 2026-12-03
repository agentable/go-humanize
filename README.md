# Go Humanize

Format file sizes, elapsed time, numbers, and count phrases as English display
text in Go. The package uses only the standard library.

## Install

```sh
go get github.com/agentable/go-humanize
```

## Show an upload summary

Keep the byte count, item count, and timestamps in your application. Format
copies of those values when rendering the summary. Pass the time at which the
summary is rendered to `Relative`. This example uses a fixed reference time.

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

## Choose a formatter

| Call | Example result |
| --- | --- |
| `Bytes(1500)` | `1.5 kB` using powers of 1000 |
| `BinaryBytes(1536)` | `1.5 KiB` using powers of 1024 |
| `Duration(90 * time.Minute)` | `1h 30m` |
| `Relative(renderedAt.Add(2*time.Hour), renderedAt)` | `in 2 hours` |
| `Number(-1234567)` | `-1,234,567` |
| `Ordinal(23)` | `23rd` |
| `Percent(0.333)` | `33.3%`. Pass a fraction such as `0.333` for 33.3 percent. |
| `Count(-1, "file", "files")` | `-1 file`. Supply both noun forms. |

For a progress bar, pass the completed fraction to `Percent`: `Percent(0.5)` returns `50%`. For a duration shorter than a microsecond, `Duration` returns `0s`.

For values that go into files, protocols, or calculations, retain the original
typed values. See the API spec for rounding, special numbers, and time
cutovers. [API contract](SPECS/00-formatting.md)

## Development

Run `task verify` from the repository root. [Agent guide](Agents.md)

## License

Agentable Commercial License. [License terms](LICENSE)
