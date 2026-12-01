// Упражнение 12.1 — Map, Filter, Reduce (эталонное решение)
package mapfilter

// Map применяет f к каждому элементу. Два параметра типа: вход T и выход U
// могут различаться (например, []int -> []string).
func Map[T, U any](s []T, f func(T) U) []U {
	if s == nil {
		return nil
	}
	// Длина известна заранее — выделяем память один раз.
	out := make([]U, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

// Filter оставляет элементы, для которых keep вернул true.
// Возвращает новый срез и не меняет исходный.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Reduce сворачивает срез в одно значение: acc = f(acc, v) для каждого v.
// Тип аккумулятора A не обязан совпадать с типом элементов T.
func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

// Contains требует comparable: оператор == есть не у всех типов
// (у срезов, map и функций его нет), и компилятор должен это знать.
func Contains[T comparable](s []T, v T) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Index возвращает индекс первого элемента, удовлетворяющего pred, или -1.
func Index[T any](s []T, pred func(T) bool) int {
	for i, v := range s {
		if pred(v) {
			return i
		}
	}
	return -1
}
