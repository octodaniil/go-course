// Упражнение 6.6 — Самые частые слова (решение)
package topk

import (
	"cmp"
	"slices"
	"strings"
)

type wordCount struct {
	word  string
	count int
}

// TopK возвращает k самых частых слов text.
func TopK(text string, k int) []string {
	if k <= 0 {
		return nil
	}
	freq := make(map[string]int)
	for _, w := range strings.Fields(text) {
		freq[strings.ToLower(w)]++
	}

	// Map нельзя отсортировать — переносим пары в срез.
	list := make([]wordCount, 0, len(freq))
	for w, c := range freq {
		list = append(list, wordCount{w, c})
	}
	// Два ключа сортировки: без второго слова с равной частотой шли бы
	// в случайном порядке (обход map случаен, а SortFunc нестабилен).
	slices.SortFunc(list, func(a, b wordCount) int {
		return cmp.Or(
			cmp.Compare(b.count, a.count), // по убыванию частоты
			strings.Compare(a.word, b.word),
		)
	})

	n := min(k, len(list))
	res := make([]string, n)
	for i := range n {
		res[i] = list[i].word
	}
	return res
}
