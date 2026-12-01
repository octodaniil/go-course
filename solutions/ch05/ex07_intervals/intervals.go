// Упражнение 5.7 — Слияние интервалов (решение)
package intervals

import (
	"cmp"
	"slices"
)

// Merge объединяет пересекающиеся интервалы.
func Merge(in [][2]int) [][2]int {
	if len(in) == 0 {
		return nil
	}
	// Сортировка работает на месте, поэтому сначала копируем: вызывающий код
	// не ожидает, что его срез переупорядочится.
	sorted := slices.Clone(in)
	slices.SortFunc(sorted, func(a, b [2]int) int {
		return cmp.Compare(a[0], b[0])
	})

	res := make([][2]int, 0, len(sorted))
	res = append(res, sorted[0])
	for _, cur := range sorted[1:] {
		// Обращаемся к последнему элементу по индексу: [2]int — значение, и
		// last := res[len(res)-1] дал бы копию, изменения которой потерялись бы.
		last := &res[len(res)-1]
		if cur[0] <= last[1] {
			last[1] = max(last[1], cur[1]) // вложенный интервал не должен «укоротить» last
		} else {
			res = append(res, cur)
		}
	}
	return res
}

// Total возвращает суммарную длину объединения интервалов.
// После слияния интервалы не пересекаются, поэтому их длины можно просто сложить.
func Total(in [][2]int) int {
	total := 0
	for _, iv := range Merge(in) {
		total += iv[1] - iv[0]
	}
	return total
}
