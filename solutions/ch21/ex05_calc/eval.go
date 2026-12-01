package calc

import (
	"errors"
	"fmt"
	"math"
)

// Ошибки вычисления.
var (
	ErrDivisionByZero  = errors.New("деление на ноль")
	ErrUnknownVariable = errors.New("неизвестная переменная")
	ErrUnknownFunction = errors.New("неизвестная функция")
	ErrArity           = errors.New("неверное число аргументов")
)

// builtin описывает встроенную функцию: допустимое число аргументов
// (maxArgs < 0 — без ограничения сверху) и реализацию.
type builtin struct {
	minArgs, maxArgs int
	fn               func(args []float64) float64
}

var builtins = map[string]builtin{
	"sqrt": {1, 1, func(a []float64) float64 { return math.Sqrt(a[0]) }},
	"abs":  {1, 1, func(a []float64) float64 { return math.Abs(a[0]) }},
	"min": {1, -1, func(a []float64) float64 {
		m := a[0]
		for _, v := range a[1:] {
			m = math.Min(m, v)
		}
		return m
	}},
	"max": {1, -1, func(a []float64) float64 {
		m := a[0]
		for _, v := range a[1:] {
			m = math.Max(m, v)
		}
		return m
	}},
}

// Eval вычисляет значение дерева n — рекурсивный обход с type switch.
func Eval(n Node, env map[string]float64) (float64, error) {
	switch n := n.(type) {
	case *Number:
		return n.Value, nil

	case *Var:
		v, ok := env[n.Name] // чтение из nil map безопасно
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrUnknownVariable, n.Name)
		}
		return v, nil

	case *Unary:
		x, err := Eval(n.X, env)
		if err != nil {
			return 0, err
		}
		return -x, nil

	case *Binary:
		l, err := Eval(n.Left, env)
		if err != nil {
			return 0, err
		}
		r, err := Eval(n.Right, env)
		if err != nil {
			return 0, err
		}
		return binary(n.Op, l, r)

	case *Call:
		b, ok := builtins[n.Func]
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrUnknownFunction, n.Func)
		}
		if len(n.Args) < b.minArgs || (b.maxArgs >= 0 && len(n.Args) > b.maxArgs) {
			return 0, fmt.Errorf("%w: %s: число аргументов должно быть %s, передано %d",
				ErrArity, n.Func, arityText(b), len(n.Args))
		}
		args := make([]float64, len(n.Args))
		for i, a := range n.Args {
			v, err := Eval(a, env)
			if err != nil {
				return 0, err
			}
			args[i] = v
		}
		return b.fn(args), nil
	}
	return 0, fmt.Errorf("неизвестный тип узла %T", n)
}

func binary(op byte, l, r float64) (float64, error) {
	switch op {
	case '+':
		return l + r, nil
	case '-':
		return l - r, nil
	case '*':
		return l * r, nil
	case '/':
		// В IEEE 754 деление на ноль даёт ±Inf, а не панику. Для
		// калькулятора это скорее ошибка пользователя — сообщаем явно.
		if r == 0 {
			return 0, ErrDivisionByZero
		}
		return l / r, nil
	case '%':
		if r == 0 {
			return 0, ErrDivisionByZero
		}
		return math.Mod(l, r), nil
	case '^':
		return math.Pow(l, r), nil
	}
	return 0, fmt.Errorf("неизвестный оператор %q", op)
}

func arityText(b builtin) string {
	switch {
	case b.maxArgs < 0:
		return fmt.Sprintf("не меньше %d", b.minArgs)
	case b.minArgs == b.maxArgs:
		return fmt.Sprintf("ровно %d", b.minArgs)
	default:
		return fmt.Sprintf("от %d до %d", b.minArgs, b.maxArgs)
	}
}

// Calc разбирает и вычисляет выражение.
func Calc(src string, env map[string]float64) (float64, error) {
	n, err := Parse(src)
	if err != nil {
		return 0, err
	}
	return Eval(n, env)
}
