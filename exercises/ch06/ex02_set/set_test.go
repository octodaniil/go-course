package set

import (
	"slices"
	"testing"
)

type setCase struct {
	name string
	a, b []string
	want []string
}

func check(t *testing.T, fname string, f func(a, b []string) []string, tests []setCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(fname+"/"+tt.name, func(t *testing.T) {
			got := f(tt.a, tt.b)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s(%v, %v) = %v, ожидалось %v", fname, tt.a, tt.b, got, tt.want)
			}
		})
	}
}

var a = []string{"go", "rust", "go", "c"}
var b = []string{"c", "java", "go"}

func TestUnion(t *testing.T) {
	check(t, "Union", Union, []setCase{
		{"пример", a, b, []string{"c", "go", "java", "rust"}},
		{"пустые", nil, nil, nil},
		{"одно пустое", []string{"b", "a", "b"}, nil, []string{"a", "b"}},
		{"одинаковые", []string{"x"}, []string{"x", "x"}, []string{"x"}},
	})
}

func TestIntersection(t *testing.T) {
	check(t, "Intersection", Intersection, []setCase{
		{"пример", a, b, []string{"c", "go"}},
		{"нет общих", []string{"a", "b"}, []string{"c", "d"}, nil},
		{"одно пустое", []string{"a"}, nil, nil},
		{"повторы", []string{"z", "z", "y"}, []string{"z", "y", "y"}, []string{"y", "z"}},
	})
}

func TestDifference(t *testing.T) {
	check(t, "Difference", Difference, []setCase{
		{"пример", a, b, []string{"rust"}},
		{"обратная", b, a, []string{"java"}},
		{"вычитаем пустое", []string{"b", "a", "a"}, nil, []string{"a", "b"}},
		{"всё вычитается", []string{"a"}, []string{"a", "b"}, nil},
	})
}

func TestInputsNotModified(t *testing.T) {
	x := []string{"b", "a", "b"}
	y := []string{"c", "a"}
	Union(x, y)
	Intersection(x, y)
	Difference(x, y)
	if !slices.Equal(x, []string{"b", "a", "b"}) || !slices.Equal(y, []string{"c", "a"}) {
		t.Errorf("функции не должны менять входные срезы: x=%v, y=%v", x, y)
	}
	if got := Union(x, y); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Union(%v, %v) = %v, ожидалось [a b c]", x, y, got)
	}
}
