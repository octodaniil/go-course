package sum

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"nil", nil, 0},
		{"пустой", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"несколько", []int{1, 2, 3, 4}, 10},
		{"отрицательные", []int{-1, -2, 3}, 0},
		{"большие", []int{1_000_000, 2_000_000, 3_000_000}, 6_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in); got != tt.want {
				t.Errorf("Sum(%v) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name   string
		in     []int
		want   int
		wantOK bool
	}{
		{"nil", nil, 0, false},
		{"пустой", []int{}, 0, false},
		{"один элемент", []int{-7}, -7, true},
		{"максимум в середине", []int{3, -1, 7, 2}, 7, true},
		{"максимум первый", []int{9, 1, 2}, 9, true},
		{"максимум последний", []int{1, 2, 10}, 10, true},
		{"все отрицательные", []int{-5, -2, -9}, -2, true},
		{"одинаковые", []int{4, 4, 4}, 4, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Max(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Max(%v) = %d, %v; ожидалось %d, %v", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
