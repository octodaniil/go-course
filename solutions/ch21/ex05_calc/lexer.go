// Итоговый проект 21.5 — Мини-интерпретатор арифметических выражений (решение)
package calc

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// TokenKind — вид токена.
type TokenKind int

// Виды токенов.
const (
	TokEOF TokenKind = iota
	TokNumber
	TokIdent
	TokPlus    // +
	TokMinus   // -
	TokStar    // *
	TokSlash   // /
	TokPercent // %
	TokCaret   // ^
	TokLParen  // (
	TokRParen  // )
	TokComma   // ,
)

// Token — лексема.
type Token struct {
	Kind TokenKind
	Text string
	Pos  int
}

// SyntaxError — ошибка разбора с позицией.
type SyntaxError struct {
	Pos int
	Msg string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("синтаксическая ошибка в позиции %d: %s", e.Pos, e.Msg)
}

// singleChar — односимвольные токены. Таблица вместо длинного switch.
var singleChar = map[byte]TokenKind{
	'+': TokPlus, '-': TokMinus, '*': TokStar, '/': TokSlash, '%': TokPercent,
	'^': TokCaret, '(': TokLParen, ')': TokRParen, ',': TokComma,
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// Tokenize разбивает src на токены.
//
// Работаем с байтами там, где это возможно (цифры, операторы — ASCII),
// и декодируем руну только для идентификаторов — чтобы поддержать имена
// вроде «скорость», но при этом считать позиции в байтах.
func Tokenize(src string) ([]Token, error) {
	var toks []Token
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++

		case isDigit(c) || c == '.':
			start, dots := i, 0
			for i < len(src) && (isDigit(src[i]) || src[i] == '.') {
				if src[i] == '.' {
					dots++
				}
				i++
			}
			text := src[start:i]
			if dots > 1 || text == "." {
				return nil, &SyntaxError{Pos: start, Msg: fmt.Sprintf("некорректное число %q", text)}
			}
			toks = append(toks, Token{TokNumber, text, start})

		default:
			if kind, ok := singleChar[c]; ok {
				toks = append(toks, Token{kind, src[i : i+1], i})
				i++
				continue
			}
			r, size := utf8.DecodeRuneInString(src[i:])
			if !unicode.IsLetter(r) && r != '_' {
				return nil, &SyntaxError{Pos: i, Msg: fmt.Sprintf("неожиданный символ %q", r)}
			}
			start := i
			for i < len(src) {
				r, size = utf8.DecodeRuneInString(src[i:])
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
					break
				}
				i += size
			}
			toks = append(toks, Token{TokIdent, src[start:i], start})
		}
	}
	return append(toks, Token{TokEOF, "", len(src)}), nil
}
