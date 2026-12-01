// Упражнение 7.8 — Санация UTF-8 (решение)
package sanitize

import (
	"strings"
	"unicode/utf8"
)

// Sanitize заменяет каждый невалидный байт на U+FFFD и возвращает число замен.
func Sanitize(b []byte) (string, int) {
	var sb strings.Builder
	sb.Grow(len(b)) // в худшем случае строка вырастет (1 байт → 3), Grow лишь подсказка
	bad := 0
	for len(b) > 0 {
		r, size := utf8.DecodeRune(b)
		// Ошибка декодирования — это RuneError с размером 1. Настоящий '�' имеет размер 3,
		// поэтому сравнивать только r == utf8.RuneError нельзя.
		if r == utf8.RuneError && size == 1 {
			bad++
		}
		// WriteRune(utf8.RuneError) пишет ровно U+FFFD — то, что нам нужно в обоих случаях.
		sb.WriteRune(r)
		b = b[size:]
	}
	return sb.String(), bad
}

// CompletePrefix возвращает длину префикса b без незавершённой последовательности в конце.
func CompletePrefix(b []byte) int {
	i := 0
	for i < len(b) {
		// FullRune == false означает: байты b[i:] — корректное НАЧАЛО символа, которому
		// не хватает продолжения. Это и есть оборванный хвост.
		if !utf8.FullRune(b[i:]) {
			return i
		}
		_, size := utf8.DecodeRune(b[i:])
		i += size
	}
	return i
}
