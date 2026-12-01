// Упражнение 6.5 — Группировка анаграмм (решение)
package anagrams

import (
	"slices"
	"strings"
)

// key возвращает «подпись» слова: его буквы в нижнем регистре, отсортированные.
// У всех анаграмм подпись одинаковая. Сортируем руны, а не байты: многобайтовые
// символы UTF-8 (кириллица) при сортировке байтов развалились бы на части.
func key(word string) string {
	r := []rune(strings.ToLower(word))
	slices.Sort(r)
	return string(r)
}

// GroupAnagrams группирует слова-анаграммы.
func GroupAnagrams(words []string) [][]string {
	groups := make(map[string][]string)
	for _, w := range words {
		k := key(w)
		groups[k] = append(groups[k], w)
	}

	res := make([][]string, 0, len(groups))
	for _, g := range groups {
		slices.Sort(g)
		res = append(res, g)
	}
	// Порядок обхода map случаен — упорядочиваем группы по первому слову.
	// Первые слова разных групп различны (иначе это была бы одна группа),
	// поэтому сравнения по первому слову достаточно.
	slices.SortFunc(res, func(a, b []string) int {
		return strings.Compare(a[0], b[0])
	})
	return res
}
