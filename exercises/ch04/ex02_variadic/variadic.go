// Упражнение 4.2 — Функции с переменным числом аргументов
//
// 1. Sum(nums ...int) int — сумма аргументов. Sum() == 0, Sum(1, 2, 3, 4) == 10.
// Должен работать и вызов со срезом: Sum(xs...).
//
// 2. Average(nums ...float64) (float64, bool) — среднее арифметическое;
// без аргументов — (0, false).
//
// 3. Max(first int, rest ...int) int — максимум из всех аргументов.
// Обрати внимание на сигнатуру: вызвать Max() без аргументов невозможно.
//
// 4. Join(sep string, parts ...string) string — склеить части через sep:
// Join(", ", "a", "b", "c") == "a, b, c";  Join(", ") == "".
//
// 5. Concat(slices ...[]int) []int — склеить несколько срезов в один новый:
// Concat([]int{1, 2}, nil, []int{3}) == [1 2 3].
//
// Проверка: go test ./exercises/ch04/ex02_variadic
//
// Подсказка: внутри функции вариативный параметр nums — обычный срез.
// Подсказка: append(res, s...) добавляет все элементы среза s.
// Подсказка: strings.Join(parts, sep) уже есть в стандартной библиотеке —
// пользоваться ею не стыдно.
package variadic

// Sum возвращает сумму всех аргументов.
func Sum(nums ...int) int {
	// TODO: реализуй
	return 0
}

// Average возвращает среднее арифметическое.
func Average(nums ...float64) (float64, bool) {
	// TODO: реализуй
	return 0, false
}

// Max возвращает максимум.
func Max(first int, rest ...int) int {
	// TODO: реализуй
	return 0
}

// Join склеивает части через разделитель.
func Join(sep string, parts ...string) string {
	// TODO: реализуй
	return ""
}

// Concat склеивает несколько срезов в один новый срез.
func Concat(slices ...[]int) []int {
	// TODO: реализуй
	return nil
}
