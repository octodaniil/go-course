// Упражнение 4.3 — Функции высшего порядка
//
// Функции в Go — обычные значения: их можно передавать в другие функции
// и возвращать из них.
//
// 1. Map(xs []int, f func(int) int) []int — новый срез из f(x) для каждого x.
// Входной срез менять нельзя. Map(nil, f) — пустой срез.
//
// 2. Filter(xs []int, p Predicate) []int — только те x, для которых p(x) == true,
// в исходном порядке.
//
// 3. Reduce(xs []int, f func(acc, x int) int, init int) int — свёртка слева
// направо: Reduce([1 2 3], f, 0) == f(f(f(0, 1), 2), 3).
//
// 4. Not(p Predicate) Predicate — предикат-«отрицание»: Not(p)(x) == !p(x).
//
// 5. Repeat(f func(int) int, n int) func(int) int — функция, применяющая f
// n раз подряд: Repeat(double, 10)(1) == 1024. При n <= 0 — тождественная.
//
// 6. MapToString(xs []int, f func(int) string) []string — как Map, но
// результат — строки. Например, MapToString(xs, strconv.Itoa).
//
// Проверка: go test ./exercises/ch04/ex03_hof
//
// Подсказка: функцию возвращают как значение: return func(x int) bool { ... }.
// Подсказка: Repeat — это функция, которая возвращает функцию с циклом внутри.
package hof

// Predicate — именованный функциональный тип: «условие на int».
type Predicate func(int) bool

// Map применяет f к каждому элементу и возвращает новый срез.
func Map(xs []int, f func(int) int) []int {
	// TODO: реализуй
	return nil
}

// Filter оставляет элементы, для которых p возвращает true.
func Filter(xs []int, p Predicate) []int {
	// TODO: реализуй
	return nil
}

// Reduce сворачивает срез слева направо.
func Reduce(xs []int, f func(acc, x int) int, init int) int {
	// TODO: реализуй
	return 0
}

// Not возвращает предикат с противоположным результатом.
func Not(p Predicate) Predicate {
	// TODO: реализуй
	return p
}

// Repeat возвращает функцию, которая применяет f n раз подряд.
func Repeat(f func(int) int, n int) func(int) int {
	// TODO: реализуй
	return func(x int) int { return 0 }
}

// MapToString превращает каждый int в строку с помощью f.
func MapToString(xs []int, f func(int) string) []string {
	// TODO: реализуй
	return nil
}
