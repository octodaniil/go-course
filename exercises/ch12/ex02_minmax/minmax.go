// Упражнение 12.2 — Ограничения типов
//
// Ограничение Number уже объявлено: любые целые и вещественные типы, ВКЛЮЧАЯ
// именованные типы на их основе (type Celsius float64, time.Duration) — за это
// отвечает тильда. Разберись, почему без ~ тесты с Celsius не скомпилировались бы.
//
// Реализуй функции:
//   - Sum[T Number](s) T — сумма (для пустого/nil — 0), результат того же типа T;
//   - Average[T Number](s) (float64, bool) — среднее; для пустого — (0, false);
//   - Max[T cmp.Ordered](s) (T, bool) — максимум; для пустого — (нулевое значение, false);
//   - MinBy(s, key) (T, bool) — элемент с минимальным key(элемент); при равенстве —
//     первый; для пустого — (нулевое значение, false);
//   - Clamp(v, lo, hi) — v, ограниченное отрезком [lo, hi].
//
// Пример:
//
//	Sum([]Celsius{20.5, 1.5}) == Celsius(22)
//	Max([]string{"pear", "zebra"}) == "zebra", true
//
// Подсказка: ~T в ограничении означает «любой тип с базовым типом T».
// Подсказка: в Go 1.21+ есть встроенные min и max.
package minmax

import "cmp"

// Number — числовые типы.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Sum возвращает сумму.
func Sum[T Number](s []T) T {
	// TODO: реализуй
	var zero T
	return zero
}

// Average возвращает среднее.
func Average[T Number](s []T) (float64, bool) {
	// TODO: реализуй
	return 0, false
}

// Max возвращает максимум.
func Max[T cmp.Ordered](s []T) (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// MinBy возвращает элемент с минимальным ключом.
func MinBy[T any, K cmp.Ordered](s []T, key func(T) K) (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// Clamp ограничивает v отрезком [lo, hi].
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	// TODO: реализуй
	var zero T
	return zero
}
