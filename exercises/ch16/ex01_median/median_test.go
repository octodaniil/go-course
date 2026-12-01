package median

import (
	"errors"
	"slices"
	"testing"
)

func TestMedian(t *testing.T) {
	tests := []struct {
		name string
		in   []float64
		want float64
	}{
		{"один элемент", []float64{7}, 7},
		{"нечётное количество", []float64{3, 1, 2}, 2},
		{"чётное количество", []float64{4, 1, 3, 2}, 2.5},
		{"два элемента", []float64{10, 20}, 15},
		{"повторы", []float64{5, 5, 5, 1}, 5},
		{"отрицательные", []float64{-3, -1, -2}, -2},
		{"дробные", []float64{0.5, 0.25}, 0.375},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got, err := Median(in)
			if err != nil {
				t.Fatalf("Median(%v): неожиданная ошибка %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Median(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestMedianEmpty(t *testing.T) {
	for _, in := range [][]float64{nil, {}} {
		got, err := Median(in)
		if !errors.Is(err, ErrEmpty) {
			t.Errorf("Median(%v) вернула ошибку %v, ожидалось ErrEmpty", in, err)
		}
		if got != 0 {
			t.Errorf("Median(%v) = %v, ожидалось 0", in, got)
		}
	}
}

func TestMedianDoesNotModifyInput(t *testing.T) {
	in := []float64{9, 2, 7, 4}
	orig := slices.Clone(in)
	if _, err := Median(in); err != nil {
		t.Fatalf("неожиданная ошибка %v", err)
	}
	if !slices.Equal(in, orig) {
		t.Errorf("Median изменила входной срез: было %v, стало %v — работай с копией", orig, in)
	}
}
