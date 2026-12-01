// Упражнение 12.2 — Ограничения типов (эталонное решение)
package minmax

import "cmp"

// Number — union-ограничение: «любой тип, чей базовый тип — один из
// перечисленных». Тильда (~) включает и именованные типы вроде
// type Celsius float64. Без тильды Sum([]Celsius{...}) не скомпилировался бы.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Sum возвращает сумму. Результат — того же типа T, поэтому
// Sum([]Celsius) вернёт Celsius, а не float64.
func Sum[T Number](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}

// Average возвращает среднее как float64. Для пустого среза — (0, false).
// Преобразование float64(v) допустимо, потому что ВСЕ типы из Number
// конвертируются во float64.
func Average[T Number](s []T) (float64, bool) {
	if len(s) == 0 {
		return 0, false
	}
	return float64(Sum(s)) / float64(len(s)), true
}

// Max возвращает максимум. cmp.Ordered — все типы с операторами < и >:
// целые, вещественные и строки (и именованные типы на их основе).
func Max[T cmp.Ordered](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	m := s[0]
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m, true
}

// MinBy возвращает элемент с минимальным ключом. Сами элементы могут быть
// любыми (any), упорядоченным должен быть только ключ K.
func MinBy[T any, K cmp.Ordered](s []T, key func(T) K) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	best, bestKey := s[0], key(s[0])
	for _, v := range s[1:] {
		if k := key(v); k < bestKey {
			best, bestKey = v, k
		}
	}
	return best, true
}

// Clamp ограничивает v отрезком [lo, hi]. Встроенные min/max (Go 1.21)
// сами дженерик-функции над cmp.Ordered.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}
