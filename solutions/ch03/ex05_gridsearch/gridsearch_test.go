package gridsearch

import "testing"

var grid = [][]int{
	{3, 8, -1, 4},
	{5, 2, 7, 1},
	{9, 6, 7, 0},
	{-2, 4, 8, -3},
}

func TestFind(t *testing.T) {
	tests := []struct {
		name             string
		grid             [][]int
		target           int
		wantRow, wantCol int
		wantFound        bool
	}{
		{"в начале", grid, 3, 0, 0, true},
		{"в середине", grid, 6, 2, 1, true},
		{"первое из нескольких", grid, 7, 1, 2, true},
		{"первое по строкам, а не по столбцам", grid, 4, 0, 3, true},
		{"в конце", grid, -3, 3, 3, true},
		{"нет", grid, 42, -1, -1, false},
		{"пустая сетка", nil, 1, -1, -1, false},
		{"рваные строки", [][]int{{1}, {}, {2, 3, 4}}, 4, 2, 2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, c, ok := Find(tt.grid, tt.target)
			if r != tt.wantRow || c != tt.wantCol || ok != tt.wantFound {
				t.Errorf("Find(%v, %d) = (%d, %d, %v), ожидалось (%d, %d, %v)",
					tt.grid, tt.target, r, c, ok, tt.wantRow, tt.wantCol, tt.wantFound)
			}
		})
	}
}

func TestFirstNonNegativeRow(t *testing.T) {
	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{"вторая строка", grid, 1},
		{"первая строка", [][]int{{1, 2}, {-1}}, 0},
		{"нет таких", [][]int{{-1, 2}, {3, -4}}, -1},
		{"пустая строка подходит", [][]int{{-1}, {}, {1}}, 1},
		{"пустая сетка", nil, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FirstNonNegativeRow(tt.grid); got != tt.want {
				t.Errorf("FirstNonNegativeRow(%v) = %d, ожидалось %d", tt.grid, got, tt.want)
			}
		})
	}
}

func TestCountRowsWithZero(t *testing.T) {
	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{"одна", grid, 1},
		{"несколько нулей в строке считаются один раз", [][]int{{0, 0, 0}, {1}, {0, 1, 0}}, 2},
		{"нет", [][]int{{1, 2}, {3}}, 0},
		{"пустая", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CountRowsWithZero(tt.grid); got != tt.want {
				t.Errorf("CountRowsWithZero(%v) = %d, ожидалось %d", tt.grid, got, tt.want)
			}
		})
	}
}
