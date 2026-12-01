// Итоговый проект 21.5 — Мини-интерпретатор арифметических выражений
//
// Полное ТЗ — в главе 21, раздел «Проект 5». Классический конвейер:
//
//	исходный текст → [лексер] → токены → [парсер] → AST → [вычислитель] → число
//
//	lexer.go  — Tokenize (этап 1)
//	ast.go    — узлы дерева и их String() (этап 2)
//	parser.go — Parse, рекурсивный спуск (этап 2)
//	eval.go   — Eval и Calc (этап 3)
//
// Этап 1. Tokenize разбивает строку на токены:
//   - пробельные символы пропускаются;
//   - число: цифры с не более чем одной точкой ("3", "3.14", ".5", "2.");
//     вторая точка ("1.2.3") — ошибка с позицией НАЧАЛА числа;
//   - идентификатор: буква или '_', затем буквы, цифры, '_';
//   - операторы и скобки: + - * / % ^ ( ) ,
//   - любой другой символ — *SyntaxError с его позицией;
//   - последним всегда идёт TokEOF с Pos = len(src).
//
// Pos — смещение в БАЙТАХ от начала строки.
//
// Подсказка: обходи строку индексом i и смотри на src[i]; для «жадного»
// чтения числа или имени заведи внутренний цикл j := i; for j < len(src) && ...
package calc

import "fmt"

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
	Text string // исходный текст токена ("" для EOF)
	Pos  int    // смещение в байтах
}

// SyntaxError — ошибка разбора с позицией.
type SyntaxError struct {
	Pos int
	Msg string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("синтаксическая ошибка в позиции %d: %s", e.Pos, e.Msg)
}

// Tokenize разбивает src на токены.
func Tokenize(src string) ([]Token, error) {
	// TODO: реализуй
	return nil, nil
}
