package calc

import (
	"strconv"
	"strings"
)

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

// 'g' с точностью -1 — минимальное представление, которое при обратном
// разборе даёт то же число: 2.5 → "2.5", 42 → "42".
func (n *Number) String() string { return strconv.FormatFloat(n.Value, 'g', -1, 64) }

func (n *Var) String() string { return n.Name }

func (n *Unary) String() string { return "(" + string(n.Op) + n.X.String() + ")" }

func (n *Binary) String() string {
	return "(" + n.Left.String() + " " + string(n.Op) + " " + n.Right.String() + ")"
}

func (n *Call) String() string {
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = a.String()
	}
	return n.Func + "(" + strings.Join(args, ", ") + ")"
}
