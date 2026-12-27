package humanize

import (
	"math"
	"testing"
)

func TestPercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   float64
		want string
	}{
		// Whole percent points expressed as fractions
		{"zero", 0, "0%"},
		{"half", 0.5, "50%"},
		{"three quarters", 0.75, "75%"},
		{"one", 1, "100%"},
		{"over one is not clamped", 1.25, "125%"},
		{"negative whole", -0.25, "-25%"},

		// One-decimal fractions
		{"one decimal", 0.333, "33.3%"},
		{"another decimal", 0.667, "66.7%"},
		{"small fraction", 0.005, "0.5%"},
		{"negative decimal", -0.125, "-12.5%"},
		{"100/3", (100.0 / 3) / 100, "33.3%"},
		{"200/3", (200.0 / 3) / 100, "66.7%"},

		// Rounding
		{"rounds to one decimal", 0.3333333, "33.3%"},
		{"rounds up", 0.6666666, "66.7%"},
		{"rounds half up", 0.123, "12.3%"},
		{"rounds positive half-tenth up", 0.0005, "0.1%"},
		{"rounds negative half-tenth down", -0.0005, "-0.1%"},

		// Sub-decimal collapses to 0%
		{"very small rounds to zero", 0.0001, "0%"},
		{"very small negative rounds to zero", -0.0001, "0%"},

		// Large values
		{"very large", 9999.999, "999999.9%"},
		{"below rounded scientific boundary", 9999.9994, "999999.9%"},
		{"rounds into scientific boundary", 9999.9996, "1e+6%"},
		{"float before scientific boundary", math.Nextafter(10000, 0), "1e+6%"},
		{"scientific boundary", 10000, "1e+6%"},
		{"float after scientific boundary", math.Nextafter(10000, math.Inf(1)), "1e+6%"},
		{"below mantissa carry", 99499, "9.9e+6%"},
		{"above mantissa carry", 99501, "1e+7%"},
		{"mantissa carry", 99999, "1e+7%"},
		{"negative large fixed", -9999.999, "-999999.9%"},
		{"negative below rounded scientific boundary", -9999.9994, "-999999.9%"},
		{"negative rounds into scientific boundary", -9999.9996, "-1e+6%"},
		{"negative float before scientific boundary", -math.Nextafter(10000, 0), "-1e+6%"},
		{"negative scientific boundary", -10000, "-1e+6%"},
		{"negative float after scientific boundary", -math.Nextafter(10000, math.Inf(1)), "-1e+6%"},
		{"negative below mantissa carry", -99499, "-9.9e+6%"},
		{"negative above mantissa carry", -99501, "-1e+7%"},
		{"negative mantissa carry", -99999, "-1e+7%"},
		{"max finite stays finite", math.MaxFloat64, "1.8e+310%"},
		{"negative max finite stays finite", -math.MaxFloat64, "-1.8e+310%"},

		// Special float values
		{"NaN", math.NaN(), "NaN%"},
		{"+Inf", math.Inf(1), "+Inf%"},
		{"-Inf", math.Inf(-1), "-Inf%"},

		// Negative zero
		{"negative zero", math.Copysign(0, -1), "0%"},
		{"smallest positive", math.SmallestNonzeroFloat64, "0%"},
		{"smallest negative", -math.SmallestNonzeroFloat64, "0%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Percent(tt.in)
			if got != tt.want {
				t.Errorf("Percent(%f) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestPercentDecimalBoundaries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		half   float64
		before string
		at     string
	}{
		{"zero rounding", 0.0005, "0%", "0.1%"},
		{"small decimal", 0.0045, "0.4%", "0.5%"},
		{"ordinary decimal", 0.5005, "50%", "50.1%"},
		{"rounds to 100 percent", 0.9995, "99.9%", "100%"},
		{"first tenth above 100 percent", 1.0005, "100%", "100.1%"},
		{"scientific cutover", 9999.9995, "999999.9%", "1e+6%"},
		{"first scientific tenth", 10500, "1e+6%", "1.1e+6%"},
		{"low exponent half", 12500, "1.2e+6%", "1.3e+6%"},
		{"low exponent carry", 99500, "9.9e+6%", "1e+7%"},
		{"middle exponent half", 1.25e100, "1.2e+102%", "1.3e+102%"},
		{"middle exponent carry", 9.95e100, "9.9e+102%", "1e+103%"},
		{"high exponent half", 1.25e307, "1.2e+309%", "1.3e+309%"},
		{"high exponent carry", 9.95e307, "9.9e+309%", "1e+310%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for _, point := range []struct {
				in   float64
				want string
			}{
				{math.Nextafter(tt.half, 0), tt.before},
				{tt.half, tt.at},
				{math.Nextafter(tt.half, math.Inf(1)), tt.at},
			} {
				for _, sign := range []float64{1, -1} {
					in, want := sign*point.in, point.want
					if sign < 0 && want != "0%" {
						want = "-" + want
					}
					if got := Percent(in); got != want {
						t.Errorf("Percent(%.17g) = %q, want %q", in, got, want)
					}
				}
			}
		})
	}
}

func TestPercentScalingOverflow(t *testing.T) {
	t.Parallel()

	boundary := math.MaxFloat64 / 1000
	tests := []struct {
		name string
		in   float64
		want string
	}{
		{"before overflow boundary", math.Nextafter(boundary, 0), "1.8e+307%"},
		{"overflow boundary", boundary, "1.8e+307%"},
		{"after overflow boundary", math.Nextafter(boundary, math.Inf(1)), "1.8e+307%"},
		{"negative before overflow boundary", -math.Nextafter(boundary, 0), "-1.8e+307%"},
		{"negative overflow boundary", -boundary, "-1.8e+307%"},
		{"negative after overflow boundary", -math.Nextafter(boundary, math.Inf(1)), "-1.8e+307%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Percent(tt.in); got != tt.want {
				t.Errorf("Percent(%g) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func BenchmarkPercent(b *testing.B) {
	cases := []struct {
		name string
		in   float64
	}{
		{"decimal", 0.333},
		{"whole", 0.75},
		{"tie", 0.5005},
		{"over_one", 1.25},
		{"scientific_cutover", 9999.9995},
		{"max", math.MaxFloat64},
		{"zero", 0},
		{"negative_zero", math.Copysign(0, -1)},
		{"nan", math.NaN()},
		{"infinity", math.Inf(1)},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				Percent(tc.in)
			}
		})
	}
}
