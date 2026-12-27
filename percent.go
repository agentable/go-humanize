package humanize

import (
	"bytes"
	"math"
	"slices"
	"strconv"
)

// Percent formats fraction as a percentage with at most one decimal place.
// A fraction of 0.333 renders as "33.3%" and 1.25 renders as "125%".
// Both 0.9995 and 1 render as "100%", so use the original values to
// track progress.
// Rounded percentages of magnitude 1e6 or more use scientific notation.
// NaN and infinities render as "NaN%", "+Inf%", and "-Inf%".
// Rounding uses the input's shortest round-trip decimal representation,
// with ties away from zero. For example, 0.5005 renders as "50.1%".
func Percent(fraction float64) string {
	switch {
	case math.IsNaN(fraction):
		return "NaN%"
	case math.IsInf(fraction, 1):
		return "+Inf%"
	case math.IsInf(fraction, -1):
		return "-Inf%"
	case fraction == 0:
		return "0%"
	}

	// Scientific form exposes the decimal digits without scaling the float.
	buf := make([]byte, 0, 24)
	decimal := strconv.AppendFloat(buf, math.Abs(fraction), 'e', -1, 64)
	digits, exponent, _ := bytes.Cut(decimal, []byte("e"))
	exp, _ := strconv.Atoi(string(exponent))
	if exp < -4 {
		return "0%"
	}
	if len(digits) > 1 {
		// The decimal point always follows the first digit.
		digits = slices.Delete(digits, 1, 2)
	}
	// The shortest float64 representation has at most 17 significant digits.
	coefficient, _ := strconv.ParseUint(string(digits), 10, 64)

	var tenths uint64
	if exp < 4 {
		tenths = roundPercent(coefficient, exp+4-len(digits))
	}
	scientific := exp >= 4 || tenths >= 10_000_000
	if scientific {
		// Round the original digits, not the fixed-format rounded result.
		tenths = roundPercent(coefficient, 2-len(digits))
		if tenths == 100 {
			tenths = 10
			exp++
		}
	}
	if tenths == 0 {
		return "0%"
	}

	if fraction < 0 {
		buf = append(buf, '-')
	}
	buf = strconv.AppendUint(buf, tenths/10, 10)
	if tenths%10 != 0 {
		buf = append(buf, '.', '0'+byte(tenths%10))
	}
	if scientific {
		buf = append(buf, 'e', '+')
		buf = strconv.AppendInt(buf, int64(exp+2), 10)
	}
	return string(append(buf, '%'))
}

// roundPercent shifts decimal digits and rounds once to an integer.
// Callers bound the power to 1e17 and the result to 1e7.
func roundPercent(coefficient uint64, shift int) uint64 {
	places := shift
	if places < 0 {
		places = -places
	}
	power := uint64(1)
	for range places {
		power *= 10
	}
	if shift >= 0 {
		return coefficient * power
	}
	return (coefficient + power/2) / power
}
