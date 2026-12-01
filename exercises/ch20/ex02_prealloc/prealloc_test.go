package prealloc

import (
	"slices"
	"testing"
)

var sinkInts []int

var sinkStrings []string

func TestSquares(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, []int{}},
		{1, []int{0}},
		{5, []int{0, 1, 4, 9, 16}},
	}
	for _, tt := range tests {
		got := Squares(tt.n)
		if len(got) != len(tt.want) || !slices.Equal(got, tt.want) {
			t.Errorf("Squares(%d) = %v, ожидалось %v", tt.n, got, tt.want)
		}
	}
}

func TestFilterPositive(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{nil, nil},
		{[]int{-1, 0, -5}, nil},
		{[]int{3, -1, 0, 7, 2}, []int{3, 7, 2}},
	}
	for _, tt := range tests {
		got := FilterPositive(tt.in)
		if !slices.Equal(got, tt.want) {
			t.Errorf("FilterPositive(%v) = %v, ожидалось %v", tt.in, got, tt.want)
		}
	}
	// Исходный срез не должен изменяться.
	in := []int{1, -2, 3, -4}
	_ = FilterPositive(in)
	if !slices.Equal(in, []int{1, -2, 3, -4}) {
		t.Errorf("FilterPositive изменила входной срез: %v", in)
	}
}

func TestFlatten(t *testing.T) {
	got := Flatten([][]int{{1, 2}, {}, {3}, nil, {4, 5, 6}})
	want := []int{1, 2, 3, 4, 5, 6}
	if !slices.Equal(got, want) {
		t.Errorf("Flatten = %v, ожидалось %v", got, want)
	}
	if got := Flatten(nil); len(got) != 0 {
		t.Errorf("Flatten(nil) = %v, ожидался пустой срез", got)
	}
}

func TestKeysSorted(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	got := KeysSorted(m)
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("KeysSorted = %v, ожидалось [a b c]", got)
	}
}

func TestAllocs(t *testing.T) {
	big := make([]int, 1000)
	for i := range big {
		big[i] = i - 500
	}
	nested := make([][]int, 100)
	for i := range nested {
		nested[i] = []int{i, i, i}
	}
	m := make(map[string]int)
	for _, k := range []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "k9", "k10"} {
		m[k] = 1
	}
	if len(Squares(1000)) != 1000 || len(FilterPositive(big)) != 499 || len(Flatten(nested)) != 300 || len(KeysSorted(m)) != 10 {
		t.Fatal("функции работают неверно — сначала добейся корректности")
	}

	tests := []struct {
		name string
		f    func()
	}{
		{"Squares(1000)", func() { sinkInts = Squares(1000) }},
		{"FilterPositive(1000)", func() { sinkInts = FilterPositive(big) }},
		{"Flatten(100x3)", func() { sinkInts = Flatten(nested) }},
		{"KeysSorted(10)", func() { sinkStrings = KeysSorted(m) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(50, tt.f); allocs > 1 {
				t.Errorf("%s: %.0f аллокаций на вызов, допустимо не больше 1 (предвыдели срез!)", tt.name, allocs)
			}
		})
	}
}
