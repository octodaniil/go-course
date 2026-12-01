// Упражнение 12.6 — Свои итераторы
//
// Итератор в Go 1.23 — это функция func(yield func(T) bool). Цикл
// for v := range seq вызывает её, а тело цикла становится функцией yield.
// Если тело сделало break, yield вернёт false — итератор обязан
// НЕМЕДЛЕННО вернуть управление.
//
// Источники (бесконечные — это нормально, если уважать yield):
//   - Count(start) — start, start+1, start+2, ...;
//   - Fibonacci() — 0, 1, 1, 2, 3, 5, 8, ...
//
// Адаптеры (ленивые: ничего не вычисляют, пока потребитель не попросит):
//   - Take(seq, n) — первые n элементов; при n <= 0 — пусто; из seq берётся
//     РОВНО столько значений, сколько нужно;
//   - Filter(seq, pred), Map(seq, f);
//   - Enumerate(seq) iter.Seq2[int, T] — пары (индекс, значение);
//   - Chunk(seq, size) iter.Seq[[]T] — порции по size, последняя может быть
//     короче; size <= 0 — пусто; каждая порция — новый срез;
//   - Zip(as, bs) iter.Seq2[A, B] — пары до конца более короткой.
//
// Пример — квадраты первых пяти нечётных чисел:
//
//	odd := Filter(Count(1), func(n int) bool { return n%2 == 1 })
//	slices.Collect(Take(Map(odd, square), 5)) // [1 9 25 49 81]
//
// Подсказка: для Zip пригодится iter.Pull — он превращает Seq в функцию
// next() (v, ok). Не забудь defer stop().
package iterators

import "iter"

// Count — бесконечная последовательность start, start+1, ...
func Count(start int) iter.Seq[int] {
	return func(yield func(int) bool) {
		// TODO: реализуй
	}
}

// Fibonacci — числа Фибоначчи.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		// TODO: реализуй
	}
}

// Take — первые n элементов.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: реализуй
	}
}

// Filter — элементы, удовлетворяющие pred.
func Filter[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: реализуй
	}
}

// Map — f(элемент) для каждого элемента.
func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		// TODO: реализуй
	}
}

// Enumerate добавляет индекс.
func Enumerate[T any](seq iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		// TODO: реализуй
	}
}

// Chunk собирает элементы в порции по size.
func Chunk[T any](seq iter.Seq[T], size int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		// TODO: реализуй
	}
}

// Zip объединяет две последовательности попарно.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		// TODO: реализуй
	}
}
