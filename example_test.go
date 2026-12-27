package humanize_test

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/agentable/go-humanize"
)

func ExampleBytes() {
	const gigabyte = 1000 * 1000 * 1000

	fmt.Println(humanize.Bytes(0))
	fmt.Println(humanize.Bytes(1500))
	fmt.Println(humanize.Bytes(1000000))
	fmt.Println(humanize.Bytes(5 * gigabyte))
	// Output:
	// 0 B
	// 1.5 kB
	// 1 MB
	// 5 GB
}

func ExampleBytes_sorting() {
	// Sort the byte counts before formatting. Different sizes can share a label.
	sizes := []int64{1_000_000, 999_500, 999_499}
	slices.Sort(sizes)
	for _, size := range sizes {
		fmt.Println(size, humanize.Bytes(size))
	}
	// Output:
	// 999499 999 kB
	// 999500 1 MB
	// 1000000 1 MB
}

func ExampleBinaryBytes() {
	const gibibyte = 1024 * 1024 * 1024

	fmt.Println(humanize.BinaryBytes(0))
	fmt.Println(humanize.BinaryBytes(1536))
	fmt.Println(humanize.BinaryBytes(1048576))
	fmt.Println(humanize.BinaryBytes(5 * gibibyte))
	// Output:
	// 0 B
	// 1.5 KiB
	// 1 MiB
	// 5 GiB
}

func ExampleNumber() {
	fmt.Println(humanize.Number(0))
	fmt.Println(humanize.Number(1234567))
	fmt.Println(humanize.Number(-1000000))
	fmt.Println(humanize.Number(123456789))
	// Output:
	// 0
	// 1,234,567
	// -1,000,000
	// 123,456,789
}

func ExamplePercent() {
	fmt.Println(humanize.Percent(0.75))
	fmt.Println(humanize.Percent(0.333))
	fmt.Println(humanize.Percent(1.0 / 3))
	fmt.Println(humanize.Percent(0))
	// Output:
	// 75%
	// 33.3%
	// 33.3%
	// 0%
}

func ExamplePercent_progress() {
	show := func(sent, total int64) {
		if sent < 0 {
			fmt.Println("Progress unknown")
			return
		}
		if total <= 0 {
			fmt.Println(humanize.Bytes(sent))
			return
		}

		fraction := float64(sent) / float64(total)
		fmt.Printf("%s of %s (%s)\n",
			humanize.Bytes(sent), humanize.Bytes(total), humanize.Percent(fraction))
		if sent > total {
			fmt.Println(humanize.Bytes(sent-total), "over estimate")
		} else {
			fmt.Println(humanize.Bytes(total-sent), "remaining")
		}
	}

	show(-1, math.MaxInt64)
	show(math.MinInt64, 1_000_000)
	show(0, 0)
	show(500, 0)
	show(500, -1)
	show(999_500, 1_000_000)
	show(1_000_000, 1_000_000)
	show(1_000_001, 1_000_000)
	// Output:
	// Progress unknown
	// Progress unknown
	// 0 B
	// 500 B
	// 500 B
	// 1 MB of 1 MB (100%)
	// 500 B remaining
	// 1 MB of 1 MB (100%)
	// 0 B remaining
	// 1 MB of 1 MB (100%)
	// 1 B over estimate
}

func ExampleDuration() {
	fmt.Println(humanize.Duration(0))
	fmt.Println(humanize.Duration(500 * time.Millisecond))
	fmt.Println(humanize.Duration(90 * time.Minute))
	fmt.Println(humanize.Duration(29 * time.Hour))
	// Output:
	// 0s
	// 500ms
	// 1h 30m
	// 1d 5h
}

func ExampleRelative() {
	// Use one reference time for every row on the page.
	ref := time.Date(2024, 2, 24, 12, 0, 0, 0, time.UTC)

	fmt.Println(humanize.Relative(ref.Add(-3*24*time.Hour), ref))
	fmt.Println(humanize.Relative(ref.Add(-7*24*time.Hour), ref))
	fmt.Println(humanize.Relative(ref.Add(-30*24*time.Hour), ref))
	fmt.Println(humanize.Relative(ref.Add(2*24*time.Hour), ref))
	// Output:
	// 3 days ago
	// 1 week ago
	// 1 month ago
	// in 2 days
}

func ExampleRelative_clockChange() {
	parse := func(s string) time.Time {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			panic(err)
		}
		return t
	}
	show := func(start, end time.Time) {
		fmt.Printf("%s · %s · %s\n", humanize.Duration(end.Sub(start)),
			humanize.Relative(end, start), humanize.Relative(start, end))
	}

	// Consecutive local noons can be 23 or 25 hours apart.
	show(parse("2026-03-07T12:00:00-05:00"), parse("2026-03-08T12:00:00-04:00"))
	show(parse("2026-10-31T12:00:00-04:00"), parse("2026-11-01T12:00:00-05:00"))
	// Output:
	// 23h · in 23 hours · 23 hours ago
	// 1d 1h · in 1 day · 1 day ago
}

func ExampleOrdinal() {
	fmt.Println(humanize.Ordinal(1))
	fmt.Println(humanize.Ordinal(2))
	fmt.Println(humanize.Ordinal(3))
	fmt.Println(humanize.Ordinal(11))
	fmt.Println(humanize.Ordinal(21))
	fmt.Println(humanize.Ordinal(100))
	// Output:
	// 1st
	// 2nd
	// 3rd
	// 11th
	// 21st
	// 100th
}

func ExampleCount() {
	fmt.Println(humanize.Count(1, "item", "items"))
	fmt.Println(humanize.Count(0, "item", "items"))
	fmt.Println(humanize.Count(1000, "item", "items"))
	fmt.Println(humanize.Count(-1, "person", "people"))
	// Output:
	// 1 item
	// 0 items
	// 1,000 items
	// -1 person
}
