// Упражнение 3.6 — Римские цифры
//
// Эталонное решение.
package roman

import "strings"

// Таблица «значение → запись», включая вычитательные пары (CM, CD, XC...).
// Благодаря парам перевод в римскую запись — это простой жадный алгоритм.
var (
	values  = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols = []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
)

// ToRoman переводит число 1..3999 в римскую запись.
func ToRoman(n int) (string, bool) {
	if n < 1 || n > 3999 {
		return "", false
	}
	var b strings.Builder
	// Жадно: пока число не меньше текущего значения — пишем символ и вычитаем.
	for i, v := range values {
		for n >= v {
			b.WriteString(symbols[i])
			n -= v
		}
	}
	return b.String(), true
}

// digit возвращает значение одной римской цифры или 0 для недопустимого байта.
func digit(c byte) int {
	switch c {
	case 'I':
		return 1
	case 'V':
		return 5
	case 'X':
		return 10
	case 'L':
		return 50
	case 'C':
		return 100
	case 'D':
		return 500
	case 'M':
		return 1000
	}
	return 0
}

// FromRoman разбирает римскую запись. Возвращает (0, false) для
// некорректной или неканонической записи.
func FromRoman(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	total := 0
	// Римские цифры — только ASCII, поэтому перебираем байты по индексу.
	for i := 0; i < len(s); i++ {
		v := digit(s[i])
		if v == 0 {
			return 0, false
		}
		// Если следующая цифра больше текущей — текущая вычитается (IV = 5-1).
		if i+1 < len(s) && digit(s[i+1]) > v {
			total -= v
		} else {
			total += v
		}
	}
	// Простой разбор принимает и неправильные строки вроде "IIII" или "IM".
	// Самая надёжная проверка канонической формы: перевести число обратно
	// и сравнить. Так одна правильная функция проверяет другую.
	if canonical, ok := ToRoman(total); !ok || canonical != s {
		return 0, false
	}
	return total, true
}
