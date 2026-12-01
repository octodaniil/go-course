package divmod

import "testing"

func TestDivMod(t *testing.T) {
	tests := []struct {
		a, b         int
		wantQ, wantR int
		wantOK       bool
	}{
		{7, 2, 3, 1, true},
		{6, 3, 2, 0, true},
		{-7, 2, -3, -1, true},
		{7, -2, -3, 1, true},
		{0, 5, 0, 0, true},
		{5, 0, 0, 0, false},
	}
	for _, tt := range tests {
		q, r, ok := DivMod(tt.a, tt.b)
		if q != tt.wantQ || r != tt.wantR || ok != tt.wantOK {
			t.Errorf("DivMod(%d, %d) = (%d, %d, %v), ожидалось (%d, %d, %v)",
				tt.a, tt.b, q, r, ok, tt.wantQ, tt.wantR, tt.wantOK)
		}
	}
}

func TestFloorDivMod(t *testing.T) {
	tests := []struct {
		a, b         int
		wantQ, wantR int
		wantOK       bool
	}{
		{7, 2, 3, 1, true},
		{-7, 2, -4, 1, true},
		{7, -2, -4, -1, true},
		{-7, -2, 3, -1, true},
		{-6, 3, -2, 0, true},
		{0, -5, 0, 0, true},
		{1, 0, 0, 0, false},
	}
	for _, tt := range tests {
		q, r, ok := FloorDivMod(tt.a, tt.b)
		if q != tt.wantQ || r != tt.wantR || ok != tt.wantOK {
			t.Errorf("FloorDivMod(%d, %d) = (%d, %d, %v), ожидалось (%d, %d, %v)",
				tt.a, tt.b, q, r, ok, tt.wantQ, tt.wantR, tt.wantOK)
		}
	}
}

func TestMinMax(t *testing.T) {
	tests := []struct {
		name             string
		in               []int
		wantMin, wantMax int
		wantOK           bool
	}{
		{"обычный", []int{3, 1, 4, 1, 5, 9, 2, 6}, 1, 9, true},
		{"один элемент", []int{42}, 42, 42, true},
		{"отрицательные", []int{-3, -10, -1}, -10, -1, true},
		{"пустой", nil, 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lo, hi, ok := MinMax(tt.in)
			if lo != tt.wantMin || hi != tt.wantMax || ok != tt.wantOK {
				t.Errorf("MinMax(%v) = (%d, %d, %v), ожидалось (%d, %d, %v)",
					tt.in, lo, hi, ok, tt.wantMin, tt.wantMax, tt.wantOK)
			}
		})
	}
}

func TestSorted(t *testing.T) {
	tests := []struct {
		a, b         int
		wantA, wantB int
	}{
		{1, 2, 1, 2},
		{2, 1, 1, 2},
		{5, 5, 5, 5},
		{-1, -9, -9, -1},
	}
	for _, tt := range tests {
		a, b := Sorted(tt.a, tt.b)
		if a != tt.wantA || b != tt.wantB {
			t.Errorf("Sorted(%d, %d) = (%d, %d), ожидалось (%d, %d)", tt.a, tt.b, a, b, tt.wantA, tt.wantB)
		}
	}
}
