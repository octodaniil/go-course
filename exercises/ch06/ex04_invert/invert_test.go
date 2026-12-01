package invert

import (
	"maps"
	"slices"
	"testing"
)

func TestInvert(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want map[int][]string
	}{
		{"пример", map[string]int{"Аня": 5, "Боря": 4, "Вера": 5}, map[int][]string{4: {"Боря"}, 5: {"Аня", "Вера"}}},
		{"все разные", map[string]int{"a": 1, "b": 2, "c": 3}, map[int][]string{1: {"a"}, 2: {"b"}, 3: {"c"}}},
		{"все одинаковые", map[string]int{"z": 0, "y": 0, "x": 0, "w": 0}, map[int][]string{0: {"w", "x", "y", "z"}}},
		{"пустая", map[string]int{}, map[int][]string{}},
		{"nil", nil, map[int][]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Повторяем несколько раз: случайный порядок обхода map должен
			// давать один и тот же результат.
			for range 5 {
				got := Invert(tt.in)
				if got == nil {
					t.Fatalf("Invert(%v) вернул nil, ожидалась пустая map", tt.in)
				}
				if !maps.EqualFunc(got, tt.want, slices.Equal[[]string]) {
					t.Fatalf("Invert(%v) = %v, ожидалось %v", tt.in, got, tt.want)
				}
			}
		})
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want [][2]int
	}{
		{"пример", map[string]int{"Аня": 5, "Боря": 4, "Вера": 5}, [][2]int{{4, 1}, {5, 2}}},
		{"отрицательные", map[string]int{"a": -1, "b": 10, "c": -1, "d": 3}, [][2]int{{-1, 2}, {3, 1}, {10, 1}}},
		{"одна", map[string]int{"a": 7}, [][2]int{{7, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Count(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
	t.Run("пустая", func(t *testing.T) {
		if got := Count(nil); len(got) != 0 {
			t.Errorf("Count(nil) = %v, ожидался пустой срез", got)
		}
	})
}
