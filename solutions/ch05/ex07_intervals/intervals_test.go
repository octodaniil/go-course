package intervals

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		in   [][2]int
		want [][2]int
	}{
		{"пример", [][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][2]int{{1, 6}, {8, 10}, {15, 18}}},
		{"соприкасаются", [][2]int{{1, 4}, {4, 5}}, [][2]int{{1, 5}}},
		{"не отсортированы", [][2]int{{5, 7}, {1, 2}}, [][2]int{{1, 2}, {5, 7}}},
		{"вложенный", [][2]int{{1, 10}, {2, 3}}, [][2]int{{1, 10}}},
		{"цепочка", [][2]int{{6, 8}, {1, 3}, {2, 4}, {4, 6}}, [][2]int{{1, 8}}},
		{"один", [][2]int{{3, 3}}, [][2]int{{3, 3}}},
		{"отрицательные", [][2]int{{-5, -1}, {-2, 0}, {2, 3}}, [][2]int{{-5, 0}, {2, 3}}},
		{"рядом, но не касаются", [][2]int{{1, 2}, {3, 4}}, [][2]int{{1, 2}, {3, 4}}},
		{"одинаковые", [][2]int{{1, 2}, {1, 2}, {1, 2}}, [][2]int{{1, 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got := Merge(in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Merge(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if !slices.Equal(in, tt.in) {
				t.Errorf("Merge не должен менять вход: был %v, стал %v", tt.in, in)
			}
		})
	}
	t.Run("пустой", func(t *testing.T) {
		if got := Merge(nil); len(got) != 0 {
			t.Errorf("Merge(nil) = %v, ожидался пустой срез", got)
		}
	})
}

func TestTotal(t *testing.T) {
	tests := []struct {
		name string
		in   [][2]int
		want int
	}{
		{"пусто", nil, 0},
		{"пересечение", [][2]int{{1, 3}, {2, 6}}, 5},
		{"раздельные", [][2]int{{1, 2}, {5, 10}}, 6},
		{"вложенные", [][2]int{{0, 100}, {10, 20}, {30, 40}}, 100},
		{"точка", [][2]int{{4, 4}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Total(tt.in); got != tt.want {
				t.Errorf("Total(%v) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		})
	}
}
