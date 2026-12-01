// Упражнение 7.1 — Палиндром с Unicode (решение)
package palindrome

import "unicode"

// IsPalindrome сообщает, является ли s палиндромом (без учёта регистра и не-буквенных символов).
func IsPalindrome(s string) bool {
	// range по строке декодирует UTF-8 и выдаёт руны. Индексация s[i] дала бы
	// байты, и для кириллицы сравнение «с двух концов» сломалось бы.
	runes := make([]rune, 0, len(s)) // рун не больше, чем байт
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			runes = append(runes, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
