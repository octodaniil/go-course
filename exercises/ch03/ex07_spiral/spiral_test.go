package spiral

import (
	"fmt"
	"slices"
	"testing"
)

func equal2D(a, b [][]int) bool {
	return slices.EqualFunc(a, b, func(x, y []int) bool { return slices.Equal(x, y) })
}

func TestSpiral(t *testing.T) {
	tests := []struct {
		n    int
		want [][]int
	}{
		{0, [][]int{}},
		{-2, [][]int{}},
		{1, [][]int{{1}}},
		{2, [][]int{
			{1, 2},
			{4, 3},
		}},
		{3, [][]int{
			{1, 2, 3},
			{8, 9, 4},
			{7, 6, 5},
		}},
		{4, [][]int{
			{1, 2, 3, 4},
			{12, 13, 14, 5},
			{11, 16, 15, 6},
			{10, 9, 8, 7},
		}},
		{5, [][]int{
			{1, 2, 3, 4, 5},
			{16, 17, 18, 19, 6},
			{15, 24, 25, 20, 7},
			{14, 23, 22, 21, 8},
			{13, 12, 11, 10, 9},
		}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.n), func(t *testing.T) {
			got := Spiral(tt.n)
			if !equal2D(got, tt.want) {
				t.Errorf("Spiral(%d) = %v, ожидалось %v", tt.n, got, tt.want)
			}
		})
	}
}

func TestOrder(t *testing.T) {
	tests := []struct {
		name string
		in   [][]int
		want []int
	}{
		{"пустая", nil, []int{}},
		{"одна строка", [][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{"один столбец", [][]int{{1}, {2}, {3}}, []int{1, 2, 3}},
		{"3x3", [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, []int{1, 2, 3, 6, 9, 8, 7, 4, 5}},
		{"3x4", [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}, []int{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7}},
		{"4x2", [][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}, []int{1, 2, 4, 6, 8, 7, 5, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Order(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Order(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestOrderOfSpiral(t *testing.T) {
	// Обход спирали по спирали даёт 1, 2, 3, ..., n*n.
	for n := 1; n <= 9; n++ {
		got := Order(Spiral(n))
		if len(got) != n*n {
			t.Fatalf("len(Order(Spiral(%d))) = %d, ожидалось %d", n, len(got), n*n)
		}
		for i, v := range got {
			if v != i+1 {
				t.Fatalf("Order(Spiral(%d))[%d] = %d, ожидалось %d", n, i, v, i+1)
			}
		}
	}
}
