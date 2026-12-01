package dedup

import (
	"slices"
	"testing"
)

func TestDedupSorted(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"пустой", []int{}, []int{}},
		{"без повторов", []int{1, 2, 3}, []int{1, 2, 3}},
		{"повторы", []int{1, 1, 2, 3, 3, 3}, []int{1, 2, 3}},
		{"все одинаковые", []int{7, 7, 7, 7}, []int{7}},
		{"отрицательные", []int{-3, -3, -1, 0, 0}, []int{-3, -1, 0}},
		{"один", []int{5}, []int{5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := slices.Clone(tt.in)
			got := DedupSorted(s)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DedupSorted(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if len(got) > 0 && &got[0] != &s[0] {
				t.Errorf("DedupSorted(%v) должен работать на месте и вернуть срез того же массива", tt.in)
			}
		})
	}
}

func TestDedup(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"пустой", []int{}, []int{}},
		{"без повторов", []int{3, 1, 2}, []int{3, 1, 2}},
		{"порядок первых вхождений", []int{3, 1, 3, 2, 1}, []int{3, 1, 2}},
		{"все одинаковые", []int{4, 4, 4}, []int{4}},
		{"повторы в конце", []int{1, 2, 3, 1, 2, 3}, []int{1, 2, 3}},
		{"отрицательные и ноль", []int{0, -1, 0, -1, 5}, []int{0, -1, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := slices.Clone(tt.in)
			got := Dedup(s)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Dedup(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if len(got) > 0 && &got[0] != &s[0] {
				t.Errorf("Dedup(%v) должен работать на месте и вернуть срез того же массива", tt.in)
			}
		})
	}
	t.Run("nil", func(t *testing.T) {
		if got := Dedup(nil); len(got) != 0 {
			t.Errorf("Dedup(nil) = %v, ожидался пустой срез", got)
		}
	})
}
