package temperature

import (
	"math"
	"testing"
)

const eps = 1e-9

func near(a, b float64) bool { return math.Abs(a-b) < eps }

func TestConstants(t *testing.T) {
	if AbsoluteZeroC != -273.15 {
		t.Errorf("AbsoluteZeroC = %v, ожидалось -273.15", AbsoluteZeroC)
	}
	if FreezingC != 0 {
		t.Errorf("FreezingC = %v, ожидалось 0", FreezingC)
	}
	if BoilingC != 100 {
		t.Errorf("BoilingC = %v, ожидалось 100", BoilingC)
	}
}

func TestCToF(t *testing.T) {
	tests := []struct {
		in   Celsius
		want Fahrenheit
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
		{-273.15, -459.67},
	}
	for _, tt := range tests {
		got := CToF(tt.in)
		if !near(float64(got), float64(tt.want)) {
			t.Errorf("CToF(%v) = %v, ожидалось %v", tt.in, got, tt.want)
		}
	}
}

func TestFToC(t *testing.T) {
	tests := []struct {
		in   Fahrenheit
		want Celsius
	}{
		{32, 0},
		{212, 100},
		{-40, -40},
		{98.6, 37},
	}
	for _, tt := range tests {
		got := FToC(tt.in)
		if !near(float64(got), float64(tt.want)) {
			t.Errorf("FToC(%v) = %v, ожидалось %v", tt.in, got, tt.want)
		}
	}
}

func TestKelvin(t *testing.T) {
	tests := []struct {
		c Celsius
		k Kelvin
	}{
		{0, 273.15},
		{-273.15, 0},
		{100, 373.15},
	}
	for _, tt := range tests {
		if got := CToK(tt.c); !near(float64(got), float64(tt.k)) {
			t.Errorf("CToK(%v) = %v, ожидалось %v", tt.c, got, tt.k)
		}
		if got := KToC(tt.k); !near(float64(got), float64(tt.c)) {
			t.Errorf("KToC(%v) = %v, ожидалось %v", tt.k, got, tt.c)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for c := Celsius(-100); c <= 100; c += 12.5 {
		if got := FToC(CToF(c)); !near(float64(got), float64(c)) {
			t.Errorf("FToC(CToF(%v)) = %v, ожидалось %v", c, got, c)
		}
	}
}
