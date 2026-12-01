// Упражнение 12.5 — Дженерик связный список и итераторы (эталонное решение)
package linkedlist

import "iter"

// node — узел двусвязного списка. Дженерик-тип может ссылаться сам на себя
// с теми же параметрами типа: *node[T].
type node[T any] struct {
	val        T
	prev, next *node[T]
}

// List — двусвязный список. Нулевое значение — пустой список.
type List[T any] struct {
	head, tail *node[T]
	size       int
}

// FromSlice создаёт список из среза.
func FromSlice[T any](s []T) *List[T] {
	l := &List[T]{}
	for _, v := range s {
		l.PushBack(v)
	}
	return l
}

// PushBack добавляет в конец.
func (l *List[T]) PushBack(v T) {
	n := &node[T]{val: v, prev: l.tail}
	if l.tail == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.size++
}

// PushFront добавляет в начало.
func (l *List[T]) PushFront(v T) {
	n := &node[T]{val: v, next: l.head}
	if l.head == nil {
		l.tail = n
	} else {
		l.head.prev = n
	}
	l.head = n
	l.size++
}

// PopFront удаляет и возвращает первый элемент.
func (l *List[T]) PopFront() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	n := l.head
	l.head = n.next
	if l.head == nil {
		l.tail = nil
	} else {
		l.head.prev = nil
	}
	l.size--
	return n.val, true
}

// Len — длина списка.
func (l *List[T]) Len() int { return l.size }

// All — итератор пар (индекс, значение) от начала к концу.
//
// Итератор — это функция, принимающая yield. Цикл for range вызывает её,
// а тело цикла становится функцией yield. Если тело сделало break,
// yield вернёт false — и мы ОБЯЗАНЫ прекратить обход (иначе рантайм
// запаникует).
func (l *List[T]) All() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for n := l.head; n != nil; n = n.next {
			if !yield(i, n.val) {
				return
			}
			i++
		}
	}
}

// Values — итератор только по значениям.
func (l *List[T]) Values() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.val) {
				return
			}
		}
	}
}

// Backward — итератор от конца к началу (как slices.Backward).
func (l *List[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.tail; n != nil; n = n.prev {
			if !yield(n.val) {
				return
			}
		}
	}
}

// Find — индекс первого вхождения v или -1. Это функция, а не метод:
// List объявлен с T any, а для == нужен comparable. Метод не может сузить
// ограничение — поэтому выносим операцию в функцию.
func Find[T comparable](l *List[T], v T) int {
	for i, x := range l.All() {
		if x == v {
			return i
		}
	}
	return -1
}

// Map создаёт новый список с другим типом элементов. Тоже функция:
// у методов в Go не бывает собственных параметров типа (U здесь — новый).
func Map[T, U any](l *List[T], f func(T) U) *List[U] {
	out := &List[U]{}
	for v := range l.Values() {
		out.PushBack(f(v))
	}
	return out
}
