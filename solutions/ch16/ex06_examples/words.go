// Упражнение 16.6 — Спецификация в Example-функциях (решение)
package examples

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// WordCount — слово и число его вхождений.
type WordCount struct {
	Word  string
	Count int
}

// String форматирует WordCount для вывода.
// Благодаря методу String fmt.Println печатает []WordCount как [the:3 and:2].
func (wc WordCount) String() string { return fmt.Sprintf("%s:%d", wc.Word, wc.Count) }

// TopWords возвращает n самых частых слов text.
func TopWords(text string, n int) []WordCount {
	if n <= 0 {
		return nil
	}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}

	result := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		result = append(result, WordCount{w, c})
	}
	// Порядок обхода map случаен, поэтому сортировка должна быть полной:
	// сначала по убыванию частоты, при равенстве — по алфавиту.
	slices.SortFunc(result, func(a, b WordCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.Word, b.Word)
	})
	return result[:min(n, len(result))]
}
