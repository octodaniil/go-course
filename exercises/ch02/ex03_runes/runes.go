// Упражнение 2.3 — Байты и руны
//
// Задача 1. Lengths(s string) (int, int) — длина строки в БАЙТАХ и в РУНАХ:
//
//	Lengths("Go")     == (2, 2)
//	Lengths("Привет") == (12, 6)
//	Lengths("😀")     == (4, 1)
//
// Задача 2. FirstRune(s string) (rune, bool) — первый символ строки и true;
// для пустой строки — (0, false):
//
//	FirstRune("Ёлка") == ('Ё', true)
//
// Задача 3. UpperASCII(b byte) byte — строчную латинскую букву ('a'..'z')
// сделать заглавной, остальные байты вернуть как есть:
//
//	UpperASCII('m') == 'M'
//	UpperASCII('5') == '5'
//
// Задача 4. Caesar(r rune, shift int) rune — шифр Цезаря для строчных
// латинских букв: сдвиг по кругу на shift позиций (shift может быть
// отрицательным и большим). Все другие руны возвращаются без изменений:
//
//	Caesar('z', 1)    == 'a'
//	Caesar('c', -3)   == 'z'
//	Caesar('m', 1000) == 'y'
//	Caesar('я', 3)    == 'я'
//
// Проверка: go test ./exercises/ch02/ex03_runes
//
// Подсказка: пакет unicode/utf8 — RuneCountInString, DecodeRuneInString.
// Подсказка: символьные константы — это числа: 'a' - 'A' == 32.
// Подсказка: в Go -3 % 26 == -3 (знак как у делимого). Как получить 23?
package runes

// Lengths возвращает длину строки в байтах и в рунах.
func Lengths(s string) (int, int) {
	// TODO: реализуй
	return 0, 0
}

// FirstRune возвращает первый символ строки.
func FirstRune(s string) (rune, bool) {
	// TODO: реализуй
	return 0, false
}

// UpperASCII переводит строчную латинскую букву в заглавную.
func UpperASCII(b byte) byte {
	// TODO: реализуй
	return 0
}

// Caesar сдвигает строчную латинскую букву по кругу на shift позиций.
func Caesar(r rune, shift int) rune {
	// TODO: реализуй
	return 0
}
