package hof

import (
	"slices"
	"strconv"
	"testing"
)

func double(x int) int  { return x * 2 }
func isEven(x int) bool { return x%2 == 0 }

func TestMap(t *testing.T) {
	tests := []struct {
		name string
		xs   []int
		f    func(int) int
		want []int
	}{
		{"удвоение", []int{1, 2, 3}, double, []int{2, 4, 6}},
		{"анонимная функция", []int{1, 2, 3}, func(x int) int { return x * x }, []int{1, 4, 9}},
		{"пустой", nil, double, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Map(tt.xs, tt.f); !slices.Equal(got, tt.want) {
				t.Errorf("Map(%v) = %v, ожидалось %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestMapDoesNotModifyInput(t *testing.T) {
	xs := []int{1, 2, 3}
	Map(xs, double)
	if !slices.Equal(xs, []int{1, 2, 3}) {
		t.Errorf("Map изменила входной срез: %v", xs)
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		xs   []int
		p    Predicate
		want []int
	}{
		{"чётные", []int{1, 2, 3, 4, 5, 6}, isEven, []int{2, 4, 6}},
		{"больше 3", []int{5, 1, 4, 2}, func(x int) bool { return x > 3 }, []int{5, 4}},
		{"ничего", []int{1, 3}, isEven, []int{}},
		{"пустой", nil, isEven, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Filter(tt.xs, tt.p); !slices.Equal(got, tt.want) {
				t.Errorf("Filter(%v) = %v, ожидалось %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestReduce(t *testing.T) {
	add := func(acc, x int) int { return acc + x }
	mul := func(acc, x int) int { return acc * x }
	tests := []struct {
		name string
		xs   []int
		f    func(acc, x int) int
		init int
		want int
	}{
		{"сумма", []int{1, 2, 3, 4}, add, 0, 10},
		{"произведение", []int{1, 2, 3, 4}, mul, 1, 24},
		{"пустой", nil, add, 42, 42},
		{"порядок важен", []int{1, 2, 3}, func(acc, x int) int { return acc*10 + x }, 0, 123},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Reduce(tt.xs, tt.f, tt.init); got != tt.want {
				t.Errorf("Reduce(%v, ..., %d) = %d, ожидалось %d", tt.xs, tt.init, got, tt.want)
			}
		})
	}
}

func TestNot(t *testing.T) {
	odd := Not(isEven)
	for x := -3; x <= 3; x++ {
		if odd(x) == isEven(x) {
			t.Errorf("Not(isEven)(%d) = %v, ожидалось %v", x, odd(x), !isEven(x))
		}
	}
}

func TestRepeat(t *testing.T) {
	inc := func(x int) int { return x + 1 }
	tests := []struct {
		n, x, want int
		f          func(int) int
		name       string
	}{
		{0, 5, 5, inc, "0 раз"},
		{3, 5, 8, inc, "3 раза +1"},
		{10, 1, 1024, double, "10 раз *2"},
		{-1, 7, 7, double, "отрицательное n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Repeat(tt.f, tt.n)(tt.x); got != tt.want {
				t.Errorf("Repeat(f, %d)(%d) = %d, ожидалось %d", tt.n, tt.x, got, tt.want)
			}
		})
	}
}

func TestMapToString(t *testing.T) {
	got := MapToString([]int{1, 22, 333}, strconv.Itoa)
	want := []string{"1", "22", "333"}
	if !slices.Equal(got, want) {
		t.Errorf("MapToString(...) = %q, ожидалось %q", got, want)
	}
}
