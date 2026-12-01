// Упражнение 4.7 — Композиция функций
//
// Эталонное решение.
package compose

// IntFunc — функция из int в int.
type IntFunc func(int) int

// Compose возвращает композицию справа налево: Compose(f, g, h)(x) == f(g(h(x))).
func Compose(fs ...IntFunc) IntFunc {
	// Копируем аргументы: при вызове Compose(fs...) вариативный параметр
	// разделяет память с исходным срезом вызывающего кода, и его изменение
	// «сломало» бы уже созданную композицию.
	fns := append([]IntFunc(nil), fs...)
	return func(x int) int {
		for i := len(fns) - 1; i >= 0; i-- {
			x = fns[i](x)
		}
		return x
	}
}

// Pipe возвращает композицию слева направо: Pipe(f, g, h)(x) == h(g(f(x))).
func Pipe(fs ...IntFunc) IntFunc {
	fns := append([]IntFunc(nil), fs...)
	return func(x int) int {
		for _, f := range fns {
			x = f(x)
		}
		return x
	}
}

// Partial фиксирует первый аргумент функции двух аргументов.
func Partial(f func(a, b int) int, a int) IntFunc {
	return func(b int) int { return f(a, b) }
}

// Curry превращает функцию двух аргументов в цепочку функций одного аргумента.
func Curry(f func(a, b int) int) func(int) IntFunc {
	// Каррирование — это Partial, применённый к каждому возможному a.
	return func(a int) IntFunc {
		return Partial(f, a)
	}
}

// Flip меняет местами аргументы функции.
func Flip(f func(a, b int) int) func(a, b int) int {
	return func(a, b int) int { return f(b, a) }
}
