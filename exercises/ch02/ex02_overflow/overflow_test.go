package overflow

import (
	"math"
	"testing"
)

func TestAddInt8(t *testing.T) {
	tests := []struct {
		a, b   int8
		want   int8
		wantOK bool
	}{
		{1, 2, 3, true},
		{100, 27, 127, true},
		{127, 1, -128, false},
		{100, 100, -56, false},
		{-128, -1, 127, false},
		{-100, -28, -128, true},
		{-128, 127, -1, true},
		{0, 0, 0, true},
	}
	for _, tt := range tests {
		got, ok := AddInt8(tt.a, tt.b)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("AddInt8(%d, %d) = (%d, %v), ожидалось (%d, %v)", tt.a, tt.b, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestMulInt32(t *testing.T) {
	tests := []struct {
		a, b   int32
		want   int32
		wantOK bool
	}{
		{6, 7, 42, true},
		{-6, 7, -42, true},
		{65536, 32767, 2147418112, true},
		{65536, 32768, math.MinInt32, false},
		{math.MaxInt32, 2, -2, false},
		{math.MinInt32, -1, math.MinInt32, false},
		{math.MinInt32, 1, math.MinInt32, true},
		{0, math.MaxInt32, 0, true},
	}
	for _, tt := range tests {
		got, ok := MulInt32(tt.a, tt.b)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("MulInt32(%d, %d) = (%d, %v), ожидалось (%d, %v)", tt.a, tt.b, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestToUint8(t *testing.T) {
	tests := []struct {
		in     int
		want   uint8
		wantOK bool
	}{
		{0, 0, true},
		{200, 200, true},
		{255, 255, true},
		{256, 0, false},
		{300, 44, false},
		{-1, 255, false},
	}
	for _, tt := range tests {
		got, ok := ToUint8(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("ToUint8(%d) = (%d, %v), ожидалось (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}
