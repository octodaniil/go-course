// Упражнение 12.7 — Группировка и итераторы стандартной библиотеки
//
// Набор дженерик-утилит для обработки коллекций:
//   - GroupBy(s, key) map[K][]T — разложить по ключу, порядок внутри группы
//     как в исходном срезе; для пустого входа — пустая, но не nil map;
//   - CountBy(s, key) map[K]int — сколько элементов в каждой группе;
//   - SortedKeys(m) []K — ключи map по возрастанию;
//   - Partition(s, pred) (yes, no []T) — разделить по условию, порядок сохраняется;
//   - Uniq(s) []T — убрать повторы, оставив первые вхождения по порядку;
//   - TopN(counts, n) []K — n самых частых ключей: по убыванию частоты, при
//     равной частоте — по возрастанию ключа; n больше числа ключей — все ключи.
//
// Пример:
//
//	GroupBy(staff, func(e Employee) string { return e.Dept })
//	// map[dev:[Анна Вера Егор] ops:[Борис Дина] sales:[Глеб]]
//
// Подсказка: maps.Keys(m) — итератор по ключам, slices.Sorted(it) — собрать
// и отсортировать, slices.Collect(it) — просто собрать.
// Подсказка: сортировка по двум критериям —
// slices.SortFunc(s, func(a, b K) int { return cmp.Or(cmp.Compare(...), cmp.Compare(...)) }).
package groupby

import "cmp"

// GroupBy раскладывает элементы по ключу.
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	// TODO: реализуй
	return nil
}

// CountBy считает элементы в каждой группе.
func CountBy[T any, K comparable](s []T, key func(T) K) map[K]int {
	// TODO: реализуй
	return nil
}

// SortedKeys возвращает ключи map по возрастанию.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	// TODO: реализуй
	return nil
}

// Partition делит срез по условию.
func Partition[T any](s []T, pred func(T) bool) (yes, no []T) {
	// TODO: реализуй
	return nil, nil
}

// Uniq убирает повторы.
func Uniq[T comparable](s []T) []T {
	// TODO: реализуй
	return nil
}

// TopN возвращает n самых частых ключей.
func TopN[K cmp.Ordered](counts map[K]int, n int) []K {
	// TODO: реализуй
	return nil
}
