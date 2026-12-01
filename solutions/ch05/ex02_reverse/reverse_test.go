package reverse

import (
	"slices"
	"testing"
)

var cases = []struct {
	name string
	in   []int
	want []int
}{
	{"пустой", []int{}, []int{}},
	{"один", []int{1}, []int{1}},
	{"два", []int{1, 2}, []int{2, 1}},
	{"нечётная длина", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
	{"чётная длина", []int{10, 20, 30, 40}, []int{40, 30, 20, 10}},
	{"повторы", []int{1, 1, 2, 2}, []int{2, 2, 1, 1}},
}

func TestReverse(t *testing.T) {
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			s := slices.Clone(tt.in)
			Reverse(s)
			if !slices.Equal(s, tt.want) {
				t.Errorf("после Reverse(%v) срез = %v, ожидалось %v", tt.in, s, tt.want)
			}
		})
	}
	t.Run("nil не паникует", func(t *testing.T) {
		Reverse(nil)
	})
}

func TestReverseInPlace(t *testing.T) {
	arr := [5]int{1, 2, 3, 4, 5}
	Reverse(arr[1:4]) // разворачиваем только середину массива
	want := [5]int{1, 4, 3, 2, 5}
	if arr != want {
		t.Errorf("Reverse(arr[1:4]) должен изменить массив на месте: получили %v, ожидалось %v", arr, want)
	}
}

func TestReversed(t *testing.T) {
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got := Reversed(in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Reversed(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if !slices.Equal(in, tt.in) {
				t.Errorf("Reversed не должен менять исходный срез: был %v, стал %v", tt.in, in)
			}
		})
	}
	t.Run("результат не делит память с исходным", func(t *testing.T) {
		in := []int{1, 2, 3}
		got := Reversed(in)
		if len(got) != 3 {
			t.Fatalf("Reversed(%v) вернул срез длины %d, ожидалось 3", in, len(got))
		}
		got[0] = 100
		if in[2] != 3 {
			t.Errorf("изменение результата Reversed изменило исходный срез: %v", in)
		}
	})
	t.Run("nil", func(t *testing.T) {
		if got := Reversed(nil); len(got) != 0 {
			t.Errorf("Reversed(nil) = %v, ожидался пустой срез", got)
		}
	})
}
