// Упражнение 16.7 — Свойства и фаззинг (решение)
package fuzz

import (
	"fmt"
	"unicode/utf8"
)

// Reverse разворачивает строку.
//
// Исправленный баг: разворот шёл по БАЙТАМ, и многобайтовые символы UTF-8
// ("п" — это 2 байта 0xD0 0xBF) превращались в мусор. Разворачиваем руны.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// CheckReverse проверяет свойства функции разворота rev на входе s.
func CheckReverse(rev func(string) string, s string) error {
	if !utf8.ValidString(s) {
		// []rune("\xff") даёт U+FFFD, и после разворота исходные байты не
		// восстановить — для таких входов свойство 2 не обязано выполняться.
		return nil
	}
	r := rev(s)

	if !utf8.ValidString(r) {
		return fmt.Errorf("свойство 1: rev(%q) = %q — некорректный UTF-8", s, r)
	}
	if rr := rev(r); rr != s {
		return fmt.Errorf("свойство 2: rev(rev(%q)) = %q, а не исходная строка", s, rr)
	}
	if a, b := utf8.RuneCountInString(s), utf8.RuneCountInString(r); a != b {
		return fmt.Errorf("свойство 3: в %q %d рун, а в rev = %q — %d", s, a, r, b)
	}
	if s != "" {
		first, _ := utf8.DecodeRuneInString(s)
		last, _ := utf8.DecodeLastRuneInString(r)
		if first != last {
			return fmt.Errorf("свойство 4: первая руна %q — %q, а последняя руна rev = %q — %q", s, first, r, last)
		}
	}
	return nil
}
