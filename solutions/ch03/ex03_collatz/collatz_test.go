package collatz

import "testing"

func TestSteps(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{1, 0},
		{2, 1},
		{6, 8},
		{7, 16},
		{27, 111},
		{97, 118},
		{871, 178},
		{0, -1},
		{-5, -1},
	}
	for _, tt := range tests {
		if got := Steps(tt.n); got != tt.want {
			t.Errorf("Steps(%d) = %d, ожидалось %d", tt.n, got, tt.want)
		}
	}
}

func TestLongest(t *testing.T) {
	tests := []struct {
		limit               int
		wantStart, wantStep int
	}{
		{1, 1, 0},
		{2, 2, 1},
		{10, 9, 19},
		{100, 97, 118},
		{1000, 871, 178},
		{0, 0, -1},
		{-10, 0, -1},
	}
	for _, tt := range tests {
		start, steps := Longest(tt.limit)
		if start != tt.wantStart || steps != tt.wantStep {
			t.Errorf("Longest(%d) = (%d, %d), ожидалось (%d, %d)", tt.limit, start, steps, tt.wantStart, tt.wantStep)
		}
	}
}

func TestPeak(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{1, 1},
		{3, 16},
		{7, 52},
		{27, 9232},
		{0, 0},
	}
	for _, tt := range tests {
		if got := Peak(tt.n); got != tt.want {
			t.Errorf("Peak(%d) = %d, ожидалось %d", tt.n, got, tt.want)
		}
	}
}
