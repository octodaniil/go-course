// Упражнение 4.3 — Функции высшего порядка
//
// Эталонное решение.
//
// (В главе про дженерики эти функции станут обобщёнными и будут работать
// с любыми типами. Пока — только с int.)
package hof

// Predicate — именованный функциональный тип: «условие на int».
type Predicate func(int) bool

// Map применяет f к каждому элементу и возвращает НОВЫЙ срез.
func Map(xs []int, f func(int) int) []int {
	res := make([]int, 0, len(xs))
	for _, x := range xs {
		res = append(res, f(x))
	}
	return res
}

// Filter оставляет элементы, для которых p возвращает true.
func Filter(xs []int, p Predicate) []int {
	res := []int{}
	for _, x := range xs {
		if p(x) {
			res = append(res, x)
		}
	}
	return res
}

// Reduce сворачивает срез слева направо: f(f(f(init, x0), x1), x2)...
func Reduce(xs []int, f func(acc, x int) int, init int) int {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

// Not возвращает предикат с противоположным результатом.
func Not(p Predicate) Predicate {
	// Возвращаем замыкание: оно «помнит» p.
	return func(x int) bool { return !p(x) }
}

// Repeat возвращает функцию, которая применяет f n раз подряд.
func Repeat(f func(int) int, n int) func(int) int {
	return func(x int) int {
		// range по int (Go 1.22+); для n <= 0 цикл не выполнится ни разу.
		for range n {
			x = f(x)
		}
		return x
	}
}

// MapToString превращает каждый int в строку с помощью f.
func MapToString(xs []int, f func(int) string) []string {
	res := make([]string, len(xs))
	for i, x := range xs {
		res[i] = f(x)
	}
	return res
}
