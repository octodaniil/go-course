// Упражнение 6.1 — Частота слов (решение)
package wordfreq

import "strings"

// WordFreq возвращает частоту каждого слова в text (без учёта регистра).
func WordFreq(text string) map[string]int {
	words := strings.Fields(text)
	// Подсказка размера: уникальных слов не больше, чем всего слов.
	freq := make(map[string]int, len(words))
	for _, w := range words {
		// Для нового ключа freq[...] вернёт 0, поэтому проверка наличия не нужна.
		freq[strings.ToLower(w)]++
	}
	return freq
}
