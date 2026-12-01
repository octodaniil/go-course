// Упражнение 4.2 — Функции с переменным числом аргументов
//
// Эталонное решение.
package variadic

import "strings"

// Sum возвращает сумму всех аргументов. Внутри функции nums — обычный []int.
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Average возвращает среднее арифметическое. ok == false, если чисел нет.
func Average(nums ...float64) (float64, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	sum := 0.0
	for _, x := range nums {
		sum += x
	}
	return sum / float64(len(nums)), true
}

// Max возвращает максимум. Сигнатура (first int, rest ...int) гарантирует
// на уровне компилятора, что хотя бы один аргумент будет передан:
// Max() просто не скомпилируется. Это лучше, чем проверка len(nums) == 0.
func Max(first int, rest ...int) int {
	m := first
	for _, x := range rest {
		m = max(m, x)
	}
	return m
}

// Join склеивает части через разделитель.
func Join(sep string, parts ...string) string {
	// Вариативный параметр можно передать дальше «как есть» через parts...:
	// новый срез при этом не создаётся.
	return strings.Join(parts, sep)
}

// Concat склеивает несколько срезов в один новый срез.
func Concat(slices ...[]int) []int {
	// Сначала считаем итоговую длину, чтобы выделить память один раз.
	n := 0
	for _, s := range slices {
		n += len(s)
	}
	res := make([]int, 0, n)
	for _, s := range slices {
		// append тоже вариативна: s... разворачивает срез в аргументы.
		res = append(res, s...)
	}
	return res
}
