package variadic

import (
	"math"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum(); got != 0 {
		t.Errorf("Sum() = %d, ожидалось 0", got)
	}
	if got := Sum(5); got != 5 {
		t.Errorf("Sum(5) = %d, ожидалось 5", got)
	}
	if got := Sum(1, 2, 3, 4); got != 10 {
		t.Errorf("Sum(1, 2, 3, 4) = %d, ожидалось 10", got)
	}
	xs := []int{10, -20, 30}
	if got := Sum(xs...); got != 20 {
		t.Errorf("Sum(%v...) = %d, ожидалось 20", xs, got)
	}
}

func TestAverage(t *testing.T) {
	tests := []struct {
		name   string
		in     []float64
		want   float64
		wantOK bool
	}{
		{"пусто", nil, 0, false},
		{"одно", []float64{4}, 4, true},
		{"несколько", []float64{1, 2, 3, 4}, 2.5, true},
		{"отрицательные", []float64{-1, 1, -3}, -1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Average(tt.in...)
			if ok != tt.wantOK || math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Average(%v...) = (%v, %v), ожидалось (%v, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		first int
		rest  []int
		want  int
	}{
		{7, nil, 7},
		{1, []int{5, 3}, 5},
		{-1, []int{-5, -3}, -1},
		{2, []int{2, 2}, 2},
	}
	for _, tt := range tests {
		if got := Max(tt.first, tt.rest...); got != tt.want {
			t.Errorf("Max(%d, %v...) = %d, ожидалось %d", tt.first, tt.rest, got, tt.want)
		}
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		sep   string
		parts []string
		want  string
	}{
		{", ", nil, ""},
		{", ", []string{"a"}, "a"},
		{", ", []string{"a", "b", "c"}, "a, b, c"},
		{"", []string{"Go", "pher"}, "Gopher"},
		{"-", []string{"", ""}, "-"},
	}
	for _, tt := range tests {
		if got := Join(tt.sep, tt.parts...); got != tt.want {
			t.Errorf("Join(%q, %q...) = %q, ожидалось %q", tt.sep, tt.parts, got, tt.want)
		}
	}
}

func TestConcat(t *testing.T) {
	got := Concat([]int{1, 2}, []int{}, nil, []int{3}, []int{4, 5})
	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("Concat(...) = %v, ожидалось %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Concat(...) = %v, ожидалось %v", got, want)
		}
	}
	if got := Concat(); len(got) != 0 {
		t.Errorf("Concat() = %v, ожидался пустой срез", got)
	}
}
