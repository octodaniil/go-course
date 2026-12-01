// Упражнение 20.2 — Предвыделение срезов (решение)
package prealloc

import "slices"

// Squares возвращает квадраты чисел от 0 до n-1.
// Размер известен заранее — make([]int, n) и запись по индексу
// (компилятор к тому же уберёт проверки границ: i < len(res) очевидно).
func Squares(n int) []int {
	res := make([]int, n)
	for i := range res {
		res[i] = i * i
	}
	return res
}

// FilterPositive возвращает положительные элементы xs.
//
// Два прохода: подсчёт и заполнение. Второй проход по уже горячему в кэше
// срезу дешевле, чем лишние перевыделения, и памяти берём ровно столько,
// сколько нужно.
func FilterPositive(xs []int) []int {
	n := 0
	for _, x := range xs {
		if x > 0 {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	res := make([]int, 0, n)
	for _, x := range xs {
		if x > 0 {
			res = append(res, x)
		}
	}
	return res
}

// Flatten склеивает срезы в один.
func Flatten(xss [][]int) []int {
	total := 0
	for _, xs := range xss {
		total += len(xs)
	}
	res := make([]int, 0, total)
	for _, xs := range xss {
		res = append(res, xs...) // ёмкости хватает — только копирование
	}
	return res
}

// KeysSorted возвращает отсортированные ключи map.
// (slices.Sorted(maps.Keys(m)) короче, но растит срез через append.)
func KeysSorted(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
