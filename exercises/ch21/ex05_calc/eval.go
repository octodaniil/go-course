package calc

import "errors"

// Этап 3. Eval вычисляет дерево:
//   - Var ищется в env (env может быть nil); нет — ErrUnknownVariable;
//   - '/' и '%' на ноль — ErrDivisionByZero; '%' — math.Mod; '^' — math.Pow;
//   - встроенные функции: sqrt(x), abs(x) — ровно 1 аргумент;
//     min(...), max(...) — 1 и больше аргументов; иначе ErrArity;
//     неизвестная функция — ErrUnknownFunction;
//   - ошибки оборачивай с контекстом: fmt.Errorf("%w: %s", ErrUnknownVariable, name).
//
// Calc(src, env) = Parse + Eval.
//
// Подсказка: type switch по типу узла — естественный способ обойти AST.
// Встроенные функции удобно хранить в map[string]builtin.

// Ошибки вычисления.
var (
	ErrDivisionByZero  = errors.New("деление на ноль")
	ErrUnknownVariable = errors.New("неизвестная переменная")
	ErrUnknownFunction = errors.New("неизвестная функция")
	ErrArity           = errors.New("неверное число аргументов")
)

// Eval вычисляет значение дерева n.
func Eval(n Node, env map[string]float64) (float64, error) {
	// TODO: реализуй
	return 0, nil
}

// Calc разбирает и вычисляет выражение.
func Calc(src string, env map[string]float64) (float64, error) {
	// TODO: реализуй
	return 0, nil
}
