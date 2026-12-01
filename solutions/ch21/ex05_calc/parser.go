package calc

import (
	"fmt"
	"strconv"
)

// parser — состояние рекурсивного спуска: список токенов и текущая позиция.
// Последний токен всегда TokEOF, поэтому peek никогда не выходит за границы.
type parser struct {
	toks []Token
	pos  int
}

func (p *parser) peek() Token { return p.toks[p.pos] }

func (p *parser) next() Token {
	t := p.toks[p.pos]
	if t.Kind != TokEOF {
		p.pos++
	}
	return t
}

func (p *parser) expect(kind TokenKind, what string) (Token, error) {
	t := p.next()
	if t.Kind != kind {
		return t, unexpected(t, "ожидалось "+what)
	}
	return t, nil
}

func unexpected(t Token, msg string) error {
	if t.Kind == TokEOF {
		return &SyntaxError{Pos: t.Pos, Msg: "неожиданный конец выражения: " + msg}
	}
	return &SyntaxError{Pos: t.Pos, Msg: fmt.Sprintf("неожиданный токен %q: %s", t.Text, msg)}
}

// Parse разбирает выражение в AST.
func Parse(src string) (Node, error) {
	toks, err := Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.Kind != TokEOF {
		return nil, unexpected(t, "ожидался конец выражения")
	}
	return n, nil
}

// expr = term { ("+" | "-") term }
//
// Левая ассоциативность получается циклом: каждый новый операнд
// «надстраивается» над уже собранным деревом: ((1 - 2) - 3).
func (p *parser) expr() (Node, error) {
	left, err := p.term()
	if err != nil {
		return nil, err
	}
	for k := p.peek().Kind; k == TokPlus || k == TokMinus; k = p.peek().Kind {
		op := p.next().Text[0]
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// term = unary { ("*" | "/" | "%") unary }
func (p *parser) term() (Node, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for k := p.peek().Kind; k == TokStar || k == TokSlash || k == TokPercent; k = p.peek().Kind {
		op := p.next().Text[0]
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// unary = ("-" | "+") unary | power
func (p *parser) unary() (Node, error) {
	switch p.peek().Kind {
	case TokMinus:
		p.next()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &Unary{Op: '-', X: x}, nil
	case TokPlus:
		p.next()
		return p.unary() // унарный плюс ничего не делает
	}
	return p.power()
}

// power = primary [ "^" unary ]
//
// Правая ассоциативность — через рекурсию: правая часть разбирается
// вызовом unary, который сам снова дойдёт до power и заберёт следующий "^".
func (p *parser) power() (Node, error) {
	base, err := p.primary()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != TokCaret {
		return base, nil
	}
	p.next()
	exp, err := p.unary()
	if err != nil {
		return nil, err
	}
	return &Binary{Op: '^', Left: base, Right: exp}, nil
}

// primary = NUMBER | IDENT [ "(" args ")" ] | "(" expr ")"
func (p *parser) primary() (Node, error) {
	t := p.next()
	switch t.Kind {
	case TokNumber:
		v, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			return nil, &SyntaxError{Pos: t.Pos, Msg: err.Error()}
		}
		return &Number{Value: v}, nil

	case TokIdent:
		if p.peek().Kind != TokLParen {
			return &Var{Name: t.Text}, nil
		}
		p.next() // "("
		return p.callArgs(t.Text)

	case TokLParen:
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRParen, "')'"); err != nil {
			return nil, err
		}
		return n, nil
	}
	return nil, unexpected(t, "ожидалось число, имя или '('")
}

// callArgs разбирает аргументы после "(" вплоть до ")".
func (p *parser) callArgs(name string) (Node, error) {
	call := &Call{Func: name}
	if p.peek().Kind == TokRParen {
		p.next()
		return call, nil // вызов без аргументов: f()
	}
	for {
		arg, err := p.expr()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
		t := p.next()
		switch t.Kind {
		case TokComma:
			continue
		case TokRParen:
			return call, nil
		}
		return nil, unexpected(t, "ожидалась ',' или ')'")
	}
}
