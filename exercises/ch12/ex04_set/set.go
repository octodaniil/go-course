// Упражнение 12.4 — Дженерик-множество
//
// Set[T comparable] — множество на основе map[T]struct{}.
//
// Требования:
//   - New(items...) *Set[T] — множество из элементов (дубликаты схлопываются);
//   - нулевое значение (var s Set[string]) тоже должно работать: Has/Len/Remove
//     на пустом, Add создаёт map при первом вызове;
//   - Add, Has, Remove, Len;
//   - All() iter.Seq[T] — итератор по элементам (порядок любой); range по нему
//     с break не должен паниковать;
//   - Union, Intersect, Difference — возвращают НОВОЕ множество, исходные не
//     меняются;
//   - Sorted(s) []T — элементы по возрастанию. Это функция, а не метод: ей
//     нужно ограничение cmp.Ordered, а метод не может ужесточить ограничение
//     типа Set (comparable).
//
// Подсказка: maps.Keys(m) уже возвращает iter.Seq[K], а slices.Sorted
// собирает итератор в отсортированный срез.
package set

import (
	"cmp"
	"iter"
)

// Set — множество.
type Set[T comparable] struct {
	m map[T]struct{}
}

// New создаёт множество из элементов.
func New[T comparable](items ...T) *Set[T] {
	// TODO: реализуй
	return &Set[T]{}
}

// Add добавляет элемент.
func (s *Set[T]) Add(v T) {
	// TODO: реализуй
}

// Has проверяет наличие элемента.
func (s *Set[T]) Has(v T) bool {
	// TODO: реализуй
	return false
}

// Remove удаляет элемент.
func (s *Set[T]) Remove(v T) {
	// TODO: реализуй
}

// Len — число элементов.
func (s *Set[T]) Len() int {
	// TODO: реализуй
	return 0
}

// All — итератор по элементам.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: реализуй
	}
}

// Union — объединение.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	// TODO: реализуй
	return nil
}

// Intersect — пересечение.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	// TODO: реализуй
	return nil
}

// Difference — разность.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	// TODO: реализуй
	return nil
}

// Sorted возвращает элементы по возрастанию.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	// TODO: реализуй
	return nil
}
