// Упражнение 4.7 — Композиция функций
//
// IntFunc — функция из int в int.
//
// 1. Compose(fs ...IntFunc) IntFunc — композиция СПРАВА НАЛЕВО, как в
// математике: Compose(f, g, h)(x) == f(g(h(x))). Без аргументов — тождественная
// функция (возвращает x).
// Compose(inc, double)(5) == inc(double(5)) == 11.
// Важно: если после вызова Compose(fs...) кто-то изменит срез fs,
// уже созданная композиция меняться не должна.
//
// 2. Pipe(fs ...IntFunc) IntFunc — то же, но СЛЕВА НАПРАВО:
// Pipe(f, g, h)(x) == h(g(f(x))).
//
// 3. Partial(f func(a, b int) int, a int) IntFunc — зафиксировать первый
// аргумент: Partial(sub, 10)(3) == sub(10, 3).
//
// 4. Curry(f func(a, b int) int) func(int) IntFunc — каррирование:
// Curry(sub)(10)(3) == sub(10, 3).
//
// 5. Flip(f func(a, b int) int) func(a, b int) int — поменять аргументы
// местами: Flip(sub)(10, 3) == sub(3, 10).
//
// Проверка: go test ./exercises/ch04/ex07_compose
//
// Подсказка: Compose(fs...) получает срез, разделяющий память с исходным.
// Сделай копию: fns := append([]IntFunc(nil), fs...).
// Подсказка: Curry легко выразить через Partial.
package compose

// IntFunc — функция из int в int.
type IntFunc func(int) int

// Compose возвращает композицию справа налево.
func Compose(fs ...IntFunc) IntFunc {
	// TODO: реализуй
	return func(x int) int { return 0 }
}

// Pipe возвращает композицию слева направо.
func Pipe(fs ...IntFunc) IntFunc {
	// TODO: реализуй
	return func(x int) int { return 0 }
}

// Partial фиксирует первый аргумент функции двух аргументов.
func Partial(f func(a, b int) int, a int) IntFunc {
	// TODO: реализуй
	return func(b int) int { return 0 }
}

// Curry превращает функцию двух аргументов в цепочку функций одного аргумента.
func Curry(f func(a, b int) int) func(int) IntFunc {
	// TODO: реализуй
	return func(a int) IntFunc { return func(b int) int { return 0 } }
}

// Flip меняет местами аргументы функции.
func Flip(f func(a, b int) int) func(a, b int) int {
	// TODO: реализуй
	return func(a, b int) int { return 0 }
}
