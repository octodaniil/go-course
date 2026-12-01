// Упражнение 3.8 — Лексер арифметических выражений
//
// Эталонное решение.
package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

// isDigit сообщает, является ли r ASCII-цифрой. Для чисел используем только
// ASCII: unicode.IsDigit пропустил бы, например, арабско-индийские цифры.
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// Tokenize разбивает выражение s на токены.
func Tokenize(s string) ([]string, error) {
	// Работаем со срезом рун: так позиции считаются в символах, а не в байтах,
	// и легко заглянуть на символ вперёд (rs[i+1]).
	rs := []rune(s)
	var tokens []string

	for i := 0; i < len(rs); {
		r := rs[i]
		start := i

		switch {
		case unicode.IsSpace(r):
			i++ // пробелы просто пропускаем

		case isDigit(r):
			for i < len(rs) && isDigit(rs[i]) {
				i++
			}
			// Дробная часть — только если после точки есть хотя бы одна цифра.
			if i+1 < len(rs) && rs[i] == '.' && isDigit(rs[i+1]) {
				i++ // точка
				for i < len(rs) && isDigit(rs[i]) {
					i++
				}
			}
			tokens = append(tokens, string(rs[start:i]))

		case unicode.IsLetter(r) || r == '_':
			for i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]) || rs[i] == '_') {
				i++
			}
			tokens = append(tokens, string(rs[start:i]))

		case strings.ContainsRune("=!<>", r) && i+1 < len(rs) && rs[i+1] == '=':
			// Жадно читаем двухсимвольный оператор: ==, !=, <=, >=.
			// Эта ветка стоит ВЫШЕ односимвольных — порядок case важен.
			tokens = append(tokens, string(rs[i:i+2]))
			i += 2

		case strings.ContainsRune("+-*/%()=<>!", r):
			tokens = append(tokens, string(r))
			i++

		default:
			return nil, fmt.Errorf("неожиданный символ %q в позиции %d", r, i)
		}
	}
	return tokens, nil
}
