package rotate

import (
	"slices"
	"testing"
)

func TestRotate(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"на 0", []int{1, 2, 3}, 0, []int{1, 2, 3}},
		{"на 1", []int{1, 2, 3, 4, 5}, 1, []int{2, 3, 4, 5, 1}},
		{"на 2", []int{1, 2, 3, 4, 5}, 2, []int{3, 4, 5, 1, 2}},
		{"на длину", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"больше длины", []int{1, 2, 3, 4, 5}, 7, []int{3, 4, 5, 1, 2}},
		{"отрицательный", []int{1, 2, 3, 4, 5}, -1, []int{5, 1, 2, 3, 4}},
		{"отрицательный больше длины", []int{1, 2, 3, 4, 5}, -12, []int{4, 5, 1, 2, 3}},
		{"один элемент", []int{9}, 5, []int{9}},
		{"пустой", []int{}, 3, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := slices.Clone(tt.in)
			Rotate(s, tt.k)
			if !slices.Equal(s, tt.want) {
				t.Errorf("Rotate(%v, %d) → %v, ожидалось %v", tt.in, tt.k, s, tt.want)
			}
		})
	}
	t.Run("nil не паникует", func(t *testing.T) {
		Rotate(nil, 3)
	})
}

func TestRotateRoundTrip(t *testing.T) {
	orig := []int{1, 2, 3, 4, 5, 6, 7}
	s := slices.Clone(orig)
	Rotate(s, 3)
	if slices.Equal(s, orig) {
		t.Fatalf("Rotate(%v, 3) не изменил срез", orig)
	}
	Rotate(s, -3)
	if !slices.Equal(s, orig) {
		t.Errorf("Rotate(s, 3) и затем Rotate(s, -3) должны вернуть исходный срез: получили %v", s)
	}
}

func TestRotateSubslice(t *testing.T) {
	arr := [6]int{0, 1, 2, 3, 4, 0}
	Rotate(arr[1:5], 1)
	want := [6]int{0, 2, 3, 4, 1, 0}
	if arr != want {
		t.Errorf("Rotate(arr[1:5], 1) должен менять массив на месте: %v, ожидалось %v", arr, want)
	}
}
