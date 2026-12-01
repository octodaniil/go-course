// Упражнение 7.2 — Статистика текста (решение)
package wordcount

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// notWordRune — разделитель слов: всё, что не буква и не цифра.
func notWordRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// Count возвращает количество рун, слов и строк в text.
func Count(text string) (runes, words, lines int) {
	// len(text) дал бы байты; руны считаем отдельно (это O(n)).
	runes = utf8.RuneCountInString(text)
	words = len(strings.FieldsFunc(text, notWordRune))
	if text != "" {
		lines = strings.Count(text, "\n")
		if !strings.HasSuffix(text, "\n") {
			lines++ // последняя строка без завершающего перевода строки
		}
	}
	return runes, words, lines
}

// LongestWord возвращает самое длинное (в рунах) слово text; при равенстве — первое.
func LongestWord(text string) string {
	best, bestLen := "", 0
	for _, w := range strings.FieldsFunc(text, notWordRune) {
		// Сравниваем длину в рунах: «дом» — 6 байт, но всего 3 символа.
		// Строгое «>» оставляет первое слово при равенстве.
		if n := utf8.RuneCountInString(w); n > bestLen {
			best, bestLen = w, n
		}
	}
	return best
}
