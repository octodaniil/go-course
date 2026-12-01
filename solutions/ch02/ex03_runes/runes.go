// Упражнение 2.3 — Байты и руны
//
// Эталонное решение.
package runes

import "unicode/utf8"

// Lengths возвращает длину строки в байтах и в рунах (символах Unicode).
func Lengths(s string) (int, int) {
	// len(s) — это всегда число БАЙТ: строка в Go — последовательность байт
	// в кодировке UTF-8. Кириллица занимает 2 байта, иероглифы 3, эмодзи 4.
	return len(s), utf8.RuneCountInString(s)
}

// FirstRune возвращает первый символ строки.
func FirstRune(s string) (rune, bool) {
	if s == "" {
		return 0, false
	}
	// s[0] вернул бы только первый БАЙТ, а не символ — для "Ё" это половинка.
	r, _ := utf8.DecodeRuneInString(s)
	return r, true
}

// UpperASCII переводит строчную латинскую букву в заглавную.
// Остальные байты возвращает без изменений.
func UpperASCII(b byte) byte {
	if b >= 'a' && b <= 'z' {
		// В ASCII строчные буквы отстоят от заглавных ровно на 32 ('a'-'A').
		// Пишем через символьные константы — так понятнее, чем «магическое» 32.
		return b - ('a' - 'A')
	}
	return b
}

// Caesar сдвигает строчную латинскую букву по кругу на shift позиций.
func Caesar(r rune, shift int) rune {
	if r < 'a' || r > 'z' {
		return r
	}
	const n = 'z' - 'a' + 1 // 26 букв
	// Номер буквы 0..25. Остаток % в Go может быть отрицательным
	// (-3 % 26 == -3), поэтому добавляем n и берём остаток ещё раз.
	pos := (int(r-'a') + shift%n + n) % n
	return 'a' + rune(pos)
}
