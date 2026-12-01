// Упражнение 6.4 — Инверсия map (решение)
package invert

import (
	"cmp"
	"slices"
)

// Invert строит обратную map «значение → отсортированные ключи».
func Invert(m map[string]int) map[int][]string {
	res := make(map[int][]string) // не nil, даже если m пустая или nil
	for k, v := range m {         // range по nil map — ноль итераций, это безопасно
		res[v] = append(res[v], k)
	}
	// Сортировка обязательна: ключи добавлялись в случайном порядке обхода m.
	// slices.Sort не меняет длину, поэтому записывать срез обратно в map не нужно.
	for _, names := range res {
		slices.Sort(names)
	}
	return res
}

// Count возвращает пары [значение, сколько раз встречается], отсортированные по значению.
func Count(m map[string]int) [][2]int {
	counts := make(map[int]int)
	for _, v := range m {
		counts[v]++
	}
	res := make([][2]int, 0, len(counts))
	for v, c := range counts {
		res = append(res, [2]int{v, c})
	}
	// Значения в counts уникальны, поэтому сортировки по первому элементу достаточно.
	slices.SortFunc(res, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	return res
}
