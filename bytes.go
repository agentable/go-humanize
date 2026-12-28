package humanize

import "strconv"

const (
	kilobyte = 1000
	megabyte = kilobyte * 1000
	gigabyte = megabyte * 1000
	terabyte = gigabyte * 1000
	petabyte = terabyte * 1000
	exabyte  = petabyte * 1000
)

const (
	_        = 1 << (iota * 10)
	kibibyte // 1 << 10
	mebibyte
	gibibyte
	tebibyte
	pebibyte
	exbibyte
)

type byteScale struct {
	unit string
	size uint64
}

type byteScales [7]byteScale

func decimalScales() byteScales {
	return byteScales{
		{unit: "B", size: 1},
		{unit: "kB", size: kilobyte},
		{unit: "MB", size: megabyte},
		{unit: "GB", size: gigabyte},
		{unit: "TB", size: terabyte},
		{unit: "PB", size: petabyte},
		{unit: "EB", size: exabyte},
	}
}

func binaryScales() byteScales {
	return byteScales{
		{unit: "B", size: 1},
		{unit: "KiB", size: kibibyte},
		{unit: "MiB", size: mebibyte},
		{unit: "GiB", size: gibibyte},
		{unit: "TiB", size: tebibyte},
		{unit: "PiB", size: pebibyte},
		{unit: "EiB", size: exbibyte},
	}
}

// Bytes formats b in powers of 1000, preserving the sign. It rounds the exact
// scaled magnitude to tenths below 10 and to whole units otherwise. Ties round
// away from zero. Rounding can change the unit. Bytes(999500) returns "1 MB".
func Bytes(b int64) string {
	scales := decimalScales()
	return formatBytes(b, &scales)
}

// BinaryBytes formats b in powers of 1024 using IEC units such as "1.5 KiB"
// and "2 MiB". It follows the same rounding rules as [Bytes].
func BinaryBytes(b int64) string {
	scales := binaryScales()
	return formatBytes(b, &scales)
}

func formatBytes(b int64, scales *byteScales) string {
	var magnitude uint64
	buf := make([]byte, 0, 16)
	if b < 0 {
		// Avoid signed overflow when b is MinInt64.
		magnitude = uint64(-(b + 1)) + 1 //nolint:gosec // For b < 0, -(b+1) is in [0, MaxInt64].
		buf = append(buf, '-')
	} else {
		magnitude = uint64(b)
	}

	exp := 0
	for exp+1 < len(scales) && magnitude >= scales[exp+1].size {
		exp++
	}

	size := scales[exp].size
	value, remainder := magnitude/size, magnitude%size
	tenths := exp > 0 && value < 10
	if tenths {
		// The largest size is 2^60, so remainder*10 fits in uint64.
		value = value*10 + remainder*10/size
		remainder = remainder * 10 % size
	}
	if remainder >= (size+1)/2 {
		value++
	}

	var fraction uint64
	if tenths {
		value, fraction = value/10, value%10
	} else if exp+1 < len(scales) && value >= scales[1].size {
		value = 1
		exp++
	}

	buf = strconv.AppendUint(buf, value, 10)
	if fraction != 0 {
		buf = append(buf, '.', '0'+byte(fraction))
	}
	buf = append(buf, ' ')
	buf = append(buf, scales[exp].unit...)
	return string(buf)
}
