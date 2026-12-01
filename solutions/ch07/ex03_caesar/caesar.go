// Упражнение 7.3 — Шифр Цезаря (решение)
package caesar

import "strings"

// shiftIn сдвигает r внутри алфавита [first, first+n), если r ему принадлежит.
// Второй результат сообщает, была ли руна из этого алфавита.
func shiftIn(r, first rune, n, shift int) (rune, bool) {
	if r < first || r >= first+rune(n) {
		return r, false
	}
	pos := int(r - first)
	// В Go остаток отрицательного числа отрицателен, поэтому «+ n) % n».
	pos = ((pos+shift)%n + n) % n
	return first + rune(pos), true
}

// Encode шифрует s шифром Цезаря со сдвигом shift.
func Encode(s string, shift int) string {
	// strings.Map проходит по РУНАМ строки и собирает результат за один проход.
	return strings.Map(func(r rune) rune {
		// Латиница и кириллица (без «ё») занимают в Unicode непрерывные диапазоны.
		for _, alpha := range []struct {
			first rune
			n     int
		}{
			{'a', 26}, {'A', 26}, {'а', 32}, {'А', 32},
		} {
			if res, ok := shiftIn(r, alpha.first, alpha.n, shift); ok {
				return res
			}
		}
		return r // всё остальное без изменений
	}, s)
}

// Decode расшифровывает s, зашифрованную со сдвигом shift.
// Расшифровка — это шифрование с обратным сдвигом.
func Decode(s string, shift int) string {
	return Encode(s, -shift)
}
