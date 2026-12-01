package calc

// Узлы AST. Каждый узел умеет печатать себя в «полностью скобочной» форме:
//
//	Number{2.5}                         → 2.5   (strconv.FormatFloat(v, 'g', -1, 64))
//	Var{"x"}                            → x
//	Unary{'-', X}                       → (-X)
//	Binary{'+', L, R}                   → (L + R)
//	Call{"max", [a, b]}                 → max(a, b)
//
// TODO (этап 2): реализуй методы String().

// Node — узел дерева выражения.
type Node interface {
	String() string
}

// Number — числовой литерал.
type Number struct{ Value float64 }

// Var — переменная.
type Var struct{ Name string }

// Unary — унарная операция (только '-').
type Unary struct {
	Op byte
	X  Node
}

// Binary — бинарная операция: '+', '-', '*', '/', '%', '^'.
type Binary struct {
	Op          byte
	Left, Right Node
}

// Call — вызов функции.
type Call struct {
	Func string
	Args []Node
}

func (n *Number) String() string { return "" } // TODO: реализуй
func (n *Var) String() string    { return "" } // TODO: реализуй
func (n *Unary) String() string  { return "" } // TODO: реализуй
func (n *Binary) String() string { return "" } // TODO: реализуй
func (n *Call) String() string   { return "" } // TODO: реализуй
