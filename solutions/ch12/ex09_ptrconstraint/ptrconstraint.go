// Упражнение 12.9 — Ограничения с методом на указателе (решение)
package ptrconstraint

import "fmt"

// Setter — ограничение: «указатель на T с методом Set».
//
// Элемент *T делает набор типов PT единственным — {*T}. Поэтому компилятор
// может (1) вывести PT, зная T, и (2) разрешить преобразование *T → PT.
type Setter[T any] interface {
	*T
	Set(string) error
}

// ParseAll создаёт значения T из строк через метод (*T).Set.
func ParseAll[T any, PT Setter[T]](items []string) ([]T, error) {
	out := make([]T, len(items))
	for i, s := range items {
		// &out[i] — адрес элемента среза (он адресуем), т.е. *T.
		// PT(...) даёт значение с методом Set, который заполнит out[i] на месте.
		if err := PT(&out[i]).Set(s); err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
	}
	return out, nil
}

// Filter возвращает элементы s, для которых keep вернул true.
//
// Параметр S ~[]E позволяет вернуть тот же именованный тип, что пришёл
// (IDs → IDs). С сигнатурой Filter[E any](s []E, ...) []E результат был бы []E.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	var out S // nil-срез типа S: make не нужен, append сам выделит память
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// FirstNonZero возвращает первое ненулевое значение.
//
// Нулевое значение T получаем через var zero T; сравнение v != zero
// разрешено, потому что T ограничен comparable.
func FirstNonZero[T comparable](vals ...T) (T, bool) {
	var zero T
	for _, v := range vals {
		if v != zero {
			return v, true
		}
	}
	return zero, false
}
