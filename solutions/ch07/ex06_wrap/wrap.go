// Упражнение 7.6 — Перенос строк (решение)
package wrap

import (
	"strings"
	"unicode/utf8"
)

// Wrap переносит text по словам так, чтобы строки были не длиннее width рун.
func Wrap(text string, width int) []string {
	words := strings.Fields(text)
	if len(words) == 0 || width <= 0 {
		return nil
	}

	var (
		lines  []string
		cur    strings.Builder
		curLen int // длина текущей строки в рунах — храним, чтобы не пересчитывать
	)
	for _, w := range words {
		wLen := utf8.RuneCountInString(w) // ширина в символах, а не в байтах
		switch {
		case curLen == 0:
			// Первое слово строки помещаем всегда — даже если оно длиннее width.
		case curLen+1+wLen <= width:
			cur.WriteByte(' ')
			curLen++
		default:
			// Не помещается: закрываем строку и начинаем новую.
			lines = append(lines, cur.String())
			cur.Reset()
			curLen = 0
		}
		cur.WriteString(w)
		curLen += wLen
	}
	return append(lines, cur.String()) // последняя строка
}
