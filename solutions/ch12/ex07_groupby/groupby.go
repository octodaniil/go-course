// Упражнение 12.7 — Группировка и итераторы стандартной библиотеки (эталонное решение)
package groupby

import (
	"cmp"
	"maps"
	"slices"
)

// GroupBy раскладывает элементы по ключу, сохраняя исходный порядок внутри
// каждой группы. K — comparable, потому что это ключ map.
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	groups := make(map[K][]T)
	for _, v := range s {
		k := key(v)
		groups[k] = append(groups[k], v)
	}
	return groups
}

// CountBy считает элементы в каждой группе.
func CountBy[T any, K comparable](s []T, key func(T) K) map[K]int {
	counts := make(map[K]int)
	for _, v := range s {
		counts[key(v)]++
	}
	return counts
}

// SortedKeys — ключи map по возрастанию. maps.Keys возвращает итератор
// (iter.Seq[K]), slices.Sorted собирает его в срез и сортирует.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	return slices.Sorted(maps.Keys(m))
}

// Partition делит срез на подходящие и неподходящие элементы.
func Partition[T any](s []T, pred func(T) bool) (yes, no []T) {
	for _, v := range s {
		if pred(v) {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	return yes, no
}

// Uniq убирает повторы, сохраняя порядок первых вхождений.
func Uniq[T comparable](s []T) []T {
	seen := make(map[T]struct{}, len(s))
	var out []T
	for _, v := range s {
		if _, dup := seen[v]; dup {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// TopN — n самых частых ключей (по убыванию частоты, при равенстве — по
// возрастанию ключа). slices.SortFunc + cmp.Compare/cmp.Or — современный
// идиоматичный способ сортировки по нескольким критериям.
func TopN[K cmp.Ordered](counts map[K]int, n int) []K {
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b K) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]), // частота по убыванию
			cmp.Compare(a, b),                 // ключ по возрастанию
		)
	})
	if n < len(keys) {
		keys = keys[:max(n, 0)]
	}
	return keys
}
