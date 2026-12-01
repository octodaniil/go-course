package safeconv

import (
	"math"
	"testing"
)

func TestAbsInt64(t *testing.T) {
	tests := []struct {
		name   string
		in     int64
		want   int64
		wantOK bool
	}{
		{"ноль", 0, 0, true},
		{"положительное", 7, 7, true},
		{"отрицательное", -5, 5, true},
		{"MaxInt64", math.MaxInt64, math.MaxInt64, true},
		{"MinInt64+1", math.MinInt64 + 1, math.MaxInt64, true},
		{"MinInt64", math.MinInt64, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := AbsInt64(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("AbsInt64(%d) = (%d, %v), ожидалось (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestToInt32(t *testing.T) {
	tests := []struct {
		name   string
		in     int64
		want   int32
		wantOK bool
	}{
		{"ноль", 0, 0, true},
		{"обычное", 42, 42, true},
		{"отрицательное", -42, -42, true},
		{"MaxInt32", math.MaxInt32, math.MaxInt32, true},
		{"MinInt32", math.MinInt32, math.MinInt32, true},
		{"MaxInt32+1", math.MaxInt32 + 1, 0, false},
		{"MinInt32-1", math.MinInt32 - 1, 0, false},
		{"MaxInt64", math.MaxInt64, 0, false},
		{"MinInt64", math.MinInt64, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ToInt32(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ToInt32(%d) = (%d, %v), ожидалось (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestAddUint64(t *testing.T) {
	tests := []struct {
		name   string
		a, b   uint64
		want   uint64
		wantOK bool
	}{
		{"нули", 0, 0, 0, true},
		{"обычная сумма", 1, 2, 3, true},
		{"ровно максимум", math.MaxUint64 - 1, 1, math.MaxUint64, true},
		{"максимум плюс ноль", math.MaxUint64, 0, math.MaxUint64, true},
		{"переполнение на 1", math.MaxUint64, 1, 0, false},
		{"переполнение максимумов", math.MaxUint64, math.MaxUint64, math.MaxUint64 - 1, false},
		{"переполнение половин", 1 << 63, 1 << 63, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := AddUint64(tt.a, tt.b)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("AddUint64(%d, %d) = (%d, %v), ожидалось (%d, %v)", tt.a, tt.b, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestSaturateInt8(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		want int8
	}{
		{"ноль", 0, 0},
		{"дробное положительное", 3.9, 3},
		{"дробное отрицательное", -3.9, -3},
		{"127", 127, 127},
		{"126.99", 126.99, 126},
		{"-128", -128, -128},
		{"-127.5", -127.5, -127},
		{"больше максимума", 1000, 127},
		{"меньше минимума", -1000, -128},
		{"огромное", 1e300, 127},
		{"+Inf", math.Inf(1), 127},
		{"-Inf", math.Inf(-1), -128},
		{"NaN", math.NaN(), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SaturateInt8(tt.in); got != tt.want {
				t.Errorf("SaturateInt8(%v) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		})
	}
}
