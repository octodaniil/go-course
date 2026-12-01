// Упражнение 12.6 — Свои итераторы (эталонное решение)
package iterators

import "iter"

// Count — бесконечная последовательность start, start+1, ...
// Бесконечный итератор безопасен: он остановится, как только потребитель
// перестанет брать значения (yield вернёт false).
func Count(start int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := start; ; n++ {
			if !yield(n) {
				return
			}
		}
	}
}

// Fibonacci — бесконечная последовательность 0, 1, 1, 2, 3, 5, ...
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

// Take — первые n элементов seq. Ленивость: из seq берётся ровно n значений.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			i++
			if i == n {
				return // выход из range останавливает и исходный итератор
			}
		}
	}
}

// Filter — только элементы, удовлетворяющие pred.
func Filter[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if pred(v) && !yield(v) {
				return
			}
		}
	}
}

// Map — f(элемент) для каждого элемента.
func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Enumerate добавляет индекс: Seq[T] -> Seq2[int, T].
func Enumerate[T any](seq iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for v := range seq {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}

// Chunk собирает элементы в порции по size (последняя может быть короче).
// Каждая порция — новый срез: потребитель может сохранить его.
func Chunk[T any](seq iter.Seq[T], size int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if size <= 0 {
			return
		}
		var buf []T
		for v := range seq {
			buf = append(buf, v)
			if len(buf) == size {
				if !yield(buf) {
					return
				}
				buf = nil // новый срез для следующей порции
			}
		}
		if len(buf) > 0 {
			yield(buf)
		}
	}
}

// Pull-итератор: иногда нужно брать значения «по требованию», а не в цикле.
// iter.Pull превращает push-итератор (Seq) в пару функций next/stop.
// Zip объединяет две последовательности попарно до конца более короткой.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextB, stop := iter.Pull(bs)
		defer stop() // обязательно освобождаем ресурсы pull-итератора
		for a := range as {
			b, ok := nextB()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}
