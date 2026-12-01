package set

import (
	"reflect"
	"testing"
)

func TestBasic(t *testing.T) {
	s := New(3, 1, 2, 3, 1)
	if s == nil {
		t.Fatal("New вернул nil")
	}
	if s.Len() != 3 {
		t.Errorf("Len() = %d, ожидалось 3 (дубликаты не считаются)", s.Len())
	}
	for _, v := range []int{1, 2, 3} {
		if !s.Has(v) {
			t.Errorf("Has(%d) = false", v)
		}
	}
	if s.Has(4) {
		t.Errorf("Has(4) = true")
	}
	s.Add(4)
	s.Remove(1)
	s.Remove(100) // удаление отсутствующего — не ошибка
	if got := Sorted(s); !reflect.DeepEqual(got, []int{2, 3, 4}) {
		t.Errorf("после Add(4), Remove(1): %v, ожидалось [2 3 4]", got)
	}
}

func TestZeroValue(t *testing.T) {
	var s Set[string]
	if s.Has("x") || s.Len() != 0 {
		t.Errorf("пустое нулевое множество ведёт себя неверно")
	}
	s.Remove("x")
	s.Add("x")
	s.Add("y")
	if !s.Has("x") || s.Len() != 2 {
		t.Errorf("нулевое значение Set должно работать после Add")
	}
}

func TestAll(t *testing.T) {
	s := New("a", "b", "c")
	seen := map[string]int{}
	for v := range s.All() {
		seen[v]++
	}
	if !reflect.DeepEqual(seen, map[string]int{"a": 1, "b": 1, "c": 1}) {
		t.Errorf("All() выдал %v, ожидалось по одному a, b, c", seen)
	}
	// Ранний выход из range не должен вызывать панику.
	n := 0
	for range s.All() {
		n++
		break
	}
	if n != 1 {
		t.Errorf("break в range по All() не сработал")
	}
}

func TestOps(t *testing.T) {
	a := New(1, 2, 3, 4)
	b := New(3, 4, 5)
	tests := []struct {
		name string
		got  *Set[int]
		want []int
	}{
		{"объединение", a.Union(b), []int{1, 2, 3, 4, 5}},
		{"пересечение", a.Intersect(b), []int{3, 4}},
		{"пересечение (наоборот)", b.Intersect(a), []int{3, 4}},
		{"разность a-b", a.Difference(b), []int{1, 2}},
		{"разность b-a", b.Difference(a), []int{5}},
		{"с пустым", a.Intersect(New[int]()), []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got == nil {
				t.Fatal("операция вернула nil")
			}
			got := Sorted(tt.got)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%v, ожидалось %v", got, tt.want)
			}
		})
	}
	// Операции не меняют исходные множества.
	if a.Len() != 4 || b.Len() != 3 {
		t.Errorf("операции изменили исходные множества: |a|=%d |b|=%d", a.Len(), b.Len())
	}
}

func TestStructElements(t *testing.T) {
	type point struct{ X, Y int }
	s := New(point{1, 2}, point{1, 2}, point{0, 0})
	if s.Len() != 2 || !s.Has(point{0, 0}) {
		t.Errorf("Set[point]: Len=%d, Has({0,0})=%v", s.Len(), s.Has(point{0, 0}))
	}
}
