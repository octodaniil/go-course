// Упражнение 12.5 — Дженерик связный список и итераторы
//
// List[T] — двусвязный список; нулевое значение — пустой список.
//
// Методы:
//   - PushBack(v), PushFront(v), PopFront() (T, bool), Len();
//   - All() iter.Seq2[int, T] — пары (индекс, значение) от начала к концу;
//   - Values() iter.Seq[T] — значения от начала к концу;
//   - Backward() iter.Seq[T] — значения от конца к началу.
//
// Функции (почему не методы — см. главу: методы не могут иметь своих
// параметров типа и не могут ужесточать ограничения):
//   - FromSlice(s) *List[T];
//   - Find(l, v) int — индекс первого вхождения или -1 (нужен comparable);
//   - Map(l, f) *List[U] — новый список из f(элемент).
//
// Пример:
//
//	l := FromSlice([]string{"a", "b"})
//	for i, v := range l.All() { fmt.Println(i, v) } // 0 a, 1 b
//	slices.Collect(l.Backward())                      // [b a]
//
// ВАЖНО: если yield вернул false (тело цикла сделало break), итератор обязан
// немедленно прекратить работу — иначе рантайм запаникует.
package linkedlist

import "iter"

type node[T any] struct {
	val        T
	prev, next *node[T]
}

// List — двусвязный список.
type List[T any] struct {
	head, tail *node[T]
	size       int
}

// FromSlice создаёт список из среза.
func FromSlice[T any](s []T) *List[T] {
	// TODO: реализуй
	return &List[T]{}
}

// PushBack добавляет в конец.
func (l *List[T]) PushBack(v T) {
	// TODO: реализуй
}

// PushFront добавляет в начало.
func (l *List[T]) PushFront(v T) {
	// TODO: реализуй
}

// PopFront удаляет и возвращает первый элемент.
func (l *List[T]) PopFront() (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// Len — длина списка.
func (l *List[T]) Len() int {
	// TODO: реализуй
	return 0
}

// All — итератор пар (индекс, значение).
func (l *List[T]) All() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		// TODO: реализуй
	}
}

// Values — итератор по значениям.
func (l *List[T]) Values() iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: реализуй
	}
}

// Backward — итератор от конца к началу.
func (l *List[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: реализуй
	}
}

// Find — индекс первого вхождения v или -1.
func Find[T comparable](l *List[T], v T) int {
	// TODO: реализуй
	return 0
}

// Map создаёт новый список из f(элемент).
func Map[T, U any](l *List[T], f func(T) U) *List[U] {
	// TODO: реализуй
	return nil
}
