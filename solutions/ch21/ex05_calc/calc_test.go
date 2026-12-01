package calc

import (
	"errors"
	"math"
	"testing"
)

// Этап 1: лексер.

func TestTokenize(t *testing.T) {
	toks, err := Tokenize("3.14 + x1*(2 - y) ^ 2 % max(a, b) / -1")
	if err != nil {
		t.Fatalf("Tokenize: неожиданная ошибка %v", err)
	}
	want := []Token{
		{TokNumber, "3.14", 0}, {TokPlus, "+", 5}, {TokIdent, "x1", 7}, {TokStar, "*", 9},
		{TokLParen, "(", 10}, {TokNumber, "2", 11}, {TokMinus, "-", 13}, {TokIdent, "y", 15},
		{TokRParen, ")", 16}, {TokCaret, "^", 18}, {TokNumber, "2", 20}, {TokPercent, "%", 22},
		{TokIdent, "max", 24}, {TokLParen, "(", 27}, {TokIdent, "a", 28}, {TokComma, ",", 29},
		{TokIdent, "b", 31}, {TokRParen, ")", 32}, {TokSlash, "/", 34}, {TokMinus, "-", 36},
		{TokNumber, "1", 37}, {TokEOF, "", 38},
	}
	if len(toks) != len(want) {
		t.Fatalf("Tokenize вернул %d токенов, ожидалось %d: %v", len(toks), len(want), toks)
	}
	for i := range want {
		if toks[i] != want[i] {
			t.Errorf("токен %d = %+v, ожидалось %+v", i, toks[i], want[i])
		}
	}
}

func TestTokenizeEmpty(t *testing.T) {
	toks, err := Tokenize("   ")
	if err != nil || len(toks) != 1 || toks[0].Kind != TokEOF || toks[0].Pos != 3 {
		t.Errorf("Tokenize(\"   \") = %v, %v; ожидался один TokEOF на позиции 3", toks, err)
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		src     string
		wantPos int
	}{
		{"2 $ 3", 2},
		{"1.2.3", 0},
		{"abc @", 4},
		{"7 & 1", 2},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, err := Tokenize(tt.src)
			var se *SyntaxError
			if !errors.As(err, &se) {
				t.Fatalf("Tokenize(%q) = %v, ожидалась *SyntaxError", tt.src, err)
			}
			if se.Pos != tt.wantPos {
				t.Errorf("Tokenize(%q): позиция ошибки %d, ожидалась %d", tt.src, se.Pos, tt.wantPos)
			}
		})
	}
}

// Этап 2: парсер. AST печатается в полностью расставленных скобках —
// так видно и приоритет, и ассоциативность.

func TestParse(t *testing.T) {
	tests := []struct{ src, want string }{
		{"42", "42"},
		{"2.5", "2.5"},
		{"x", "x"},
		{"1 + 2 * 3", "(1 + (2 * 3))"},
		{"(1 + 2) * 3", "((1 + 2) * 3)"},
		{"1 - 2 - 3", "((1 - 2) - 3)"},
		{"8 / 4 / 2", "((8 / 4) / 2)"},
		{"2 ^ 3 ^ 2", "(2 ^ (3 ^ 2))"},
		{"-2 ^ 2", "(-(2 ^ 2))"},
		{"2 ^ -1", "(2 ^ (-1))"},
		{"--x", "(-(-x))"},
		{"+x", "x"},
		{"a % b * c", "((a % b) * c)"},
		{"max(1, x, 2*y)", "max(1, x, (2 * y))"},
		{"sqrt(abs(-16))", "sqrt(abs((-16)))"},
		{"((((7))))", "7"},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			n, err := Parse(tt.src)
			if err != nil {
				t.Fatalf("Parse(%q): неожиданная ошибка %v", tt.src, err)
			}
			if n == nil {
				t.Fatalf("Parse(%q) вернул nil-узел без ошибки", tt.src)
			}
			if got := n.String(); got != tt.want {
				t.Errorf("Parse(%q) = %s, ожидалось %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		src     string
		wantPos int
	}{
		{"", 0},
		{"1 +", 3},
		{"(1 + 2", 6},
		{"1 2", 2},
		{")", 0},
		{"1 + * 2", 4},
		{"f(1,)", 4},
		{"f(1 2)", 4},
		{"2 $ 3", 2}, // ошибка лексера тоже должна дойти до вызывающего
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, err := Parse(tt.src)
			var se *SyntaxError
			if !errors.As(err, &se) {
				t.Fatalf("Parse(%q) = %v, ожидалась *SyntaxError", tt.src, err)
			}
			if se.Pos != tt.wantPos {
				t.Errorf("Parse(%q): позиция ошибки %d, ожидалась %d (%v)", tt.src, se.Pos, tt.wantPos, se)
			}
			if se.Error() == "" {
				t.Error("SyntaxError.Error() пустая")
			}
		})
	}
}

// Этап 3: вычисление.

func TestCalc(t *testing.T) {
	env := map[string]float64{"x": 3, "y": 4, "pi": math.Pi}
	tests := []struct {
		src  string
		want float64
	}{
		{"1 + 2 * 3", 7},
		{"(1 + 2) * 3", 9},
		{"10 / 4", 2.5},
		{"7 % 3", 1},
		{"2 ^ 3 ^ 2", 512},
		{"-2 ^ 2", -4},
		{"2 ^ -1", 0.5},
		{"sqrt(x*x + y*y)", 5},
		{"abs(-7.5)", 7.5},
		{"max(1, x, y, 2)", 4},
		{"min(x, y)", 3},
		{"--x", 3},
		{"1 - 2 - 3", -4},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			got, err := Calc(tt.src, env)
			if err != nil {
				t.Fatalf("Calc(%q): неожиданная ошибка %v", tt.src, err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Calc(%q) = %v, ожидалось %v", tt.src, got, tt.want)
			}
		})
	}
}

func TestCalcErrors(t *testing.T) {
	tests := []struct {
		src     string
		wantErr error
	}{
		{"1 / 0", ErrDivisionByZero},
		{"5 % (2 - 2)", ErrDivisionByZero},
		{"z + 1", ErrUnknownVariable},
		{"foo(1)", ErrUnknownFunction},
		{"sqrt(1, 2)", ErrArity},
		{"abs()", ErrArity},
		{"max()", ErrArity},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, err := Calc(tt.src, nil)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Calc(%q) = %v, ожидалась %v", tt.src, err, tt.wantErr)
			}
		})
	}
	var se *SyntaxError
	if _, err := Calc("1 +", nil); !errors.As(err, &se) {
		t.Errorf("Calc(\"1 +\") = %v, ожидалась *SyntaxError", err)
	}
}

func TestEvalAST(t *testing.T) {
	// AST можно собрать и вручную — парсер не единственный источник деревьев.
	tree := &Binary{Op: '*', Left: &Number{Value: 6}, Right: &Unary{Op: '-', X: &Var{Name: "k"}}}
	got, err := Eval(tree, map[string]float64{"k": 7})
	if err != nil || got != -42 {
		t.Errorf("Eval(6 * -k) = %v, %v; ожидалось -42", got, err)
	}
	if s := tree.String(); s != "(6 * (-k))" {
		t.Errorf("String() = %q, ожидалось %q", s, "(6 * (-k))")
	}
}
