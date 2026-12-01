// Упражнение 12.4 — Дженерик-множество (эталонное решение)
package set

import (
	"cmp"
	"iter"
	"maps"
	"slices"
)

// Set — множество на map. Ключи map обязаны быть comparable, поэтому и
// параметр типа ограничен comparable. struct{} в значении не занимает памяти.
type Set[T comparable] struct {
	m map[T]struct{}
}

// New создаёт множество из элементов.
func New[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, v := range items {
		s.m[v] = struct{}{}
	}
	return s
}

// Add добавляет элемент. Ленивая инициализация делает рабочим и нулевое
// значение Set.
func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

// Has проверяет наличие. Чтение из nil-map безопасно.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Remove удаляет элемент (delete из nil-map — тоже безопасно).
func (s *Set[T]) Remove(v T) { delete(s.m, v) }

// Len — число элементов.
func (s *Set[T]) Len() int { return len(s.m) }

// All — итератор по элементам (порядок не определён, как у map).
// maps.Keys уже возвращает iter.Seq[T] — просто передаём его дальше.
func (s *Set[T]) All() iter.Seq[T] { return maps.Keys(s.m) }

// Union — объединение: новое множество, исходные не меняются.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	out := New[T]()
	for v := range s.All() {
		out.Add(v)
	}
	for v := range other.All() {
		out.Add(v)
	}
	return out
}

// Intersect — пересечение. Обходим меньшее множество — так быстрее.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	small, big := s, other
	if small.Len() > big.Len() {
		small, big = big, small
	}
	out := New[T]()
	for v := range small.All() {
		if big.Has(v) {
			out.Add(v)
		}
	}
	return out
}

// Difference — элементы s, которых нет в other.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	out := New[T]()
	for v := range s.All() {
		if !other.Has(v) {
			out.Add(v)
		}
	}
	return out
}

// Sorted — отсортированные элементы. Это ФУНКЦИЯ, а не метод: методу нельзя
// добавить более строгое ограничение (cmp.Ordered), чем у типа (comparable),
// и нельзя ввести собственные параметры типа.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	return slices.Sorted(s.All())
}
