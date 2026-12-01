package floats

import (
	"math"
	"testing"
)

func TestAlmostEqual(t *testing.T) {
	tests := []struct {
		a, b, eps float64
		want      bool
	}{
		{0.1 + 0.2, 0.3, 1e-9, true},
		{1.0, 1.0, 0, true},
		{1.0, 1.1, 0.01, false},
		{1.0, 1.1, 0.2, true},
		{-5, 5, 1, false},
		{1e10, 1e10 + 1e-3, 1e-2, true},
	}
	for _, tt := range tests {
		if got := AlmostEqual(tt.a, tt.b, tt.eps); got != tt.want {
			t.Errorf("AlmostEqual(%v, %v, %v) = %v, ожидалось %v", tt.a, tt.b, tt.eps, got, tt.want)
		}
	}
}

func TestRoundTo(t *testing.T) {
	tests := []struct {
		x      float64
		digits int
		want   float64
	}{
		{3.14159, 2, 3.14},
		{3.14159, 0, 3},
		{2.5, 0, 3},
		{-2.5, 0, -3},
		{1.005, 1, 1.0},
		{123.456, 1, 123.5},
		{0.125, 2, 0.13},
	}
	for _, tt := range tests {
		got := RoundTo(tt.x, tt.digits)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("RoundTo(%v, %d) = %v, ожидалось %v", tt.x, tt.digits, got, tt.want)
		}
	}
}

func TestFormatCents(t *testing.T) {
	tests := []struct {
		in   int64
		want string
	}{
		{0, "0.00"},
		{5, "0.05"},
		{1234, "12.34"},
		{100, "1.00"},
		{-5, "-0.05"},
		{-1234, "-12.34"},
		{123456789, "1234567.89"},
	}
	for _, tt := range tests {
		if got := FormatCents(tt.in); got != tt.want {
			t.Errorf("FormatCents(%d) = %q, ожидалось %q", tt.in, got, tt.want)
		}
	}
}

func TestClassify(t *testing.T) {
	zero := 0.0
	tests := []struct {
		name string
		x    float64
		want string
	}{
		{"NaN", math.NaN(), "NaN"},
		{"0/0", zero / zero, "NaN"},
		{"+Inf", math.Inf(1), "+Inf"},
		{"1/0", 1 / zero, "+Inf"},
		{"-Inf", math.Inf(-1), "-Inf"},
		{"ноль", 0, "ноль"},
		{"минус ноль", math.Copysign(0, -1), "ноль"},
		{"обычное", 3.5, "число"},
		{"отрицательное", -1e300, "число"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Classify(tt.x); got != tt.want {
				t.Errorf("Classify(%v) = %q, ожидалось %q", tt.x, got, tt.want)
			}
		})
	}
}
