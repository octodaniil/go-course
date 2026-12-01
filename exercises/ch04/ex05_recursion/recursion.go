// Упражнение 4.5 — Рекурсия и мемоизация
//
// 1. Memoize(f func(int) int) func(int) int — вернуть функцию, которая
// возвращает то же, что f, но для каждого аргумента вызывает f не больше
// одного раза (результаты запоминаются в кэше). У каждого вызова Memoize —
// свой кэш.
//
// 2. Fib(n int) int — n-е число Фибоначчи (0, 1, 1, 2, 3, 5, ...).
// Fib(90) должна считаться мгновенно: наивная рекурсия займёт годы!
// Используй Memoize.
//
// 3. Hanoi(n int, from, to, via string) []string — решить «Ханойские башни»:
// перенести n дисков со стержня from на to, используя via. Ход — строка
// "откуда->куда". Hanoi(2, "A", "C", "B") == ["A->B" "A->C" "B->C"].
// Для n <= 0 — пустой результат. Всего ходов должно быть 2^n - 1.
//
// 4. Power(x float64, n int) float64 — x в степени n (n может быть
// отрицательным) за O(log n) умножений: x^n = (x^(n/2))^2.
//
// Проверка: go test ./exercises/ch04/ex05_recursion
//
// Подсказка: кэш — это map[int]int (глава 6): v, ok := cache[x].
// Подсказка: рекурсивная анонимная функция:
//
//	var fib func(int) int
//	fib = func(k int) int { ... fib(k-1) ... }
//
// Подсказка: Ханой: перенеси n-1 диск на via, самый большой — на to,
// затем n-1 диск с via на to.
package recursion

// Memoize возвращает версию f, которая запоминает уже посчитанные результаты.
func Memoize(f func(int) int) func(int) int {
	// TODO: реализуй
	return func(int) int { return 0 }
}

// Fib возвращает n-е число Фибоначчи.
func Fib(n int) int {
	// TODO: реализуй
	return 0
}

// Hanoi возвращает ходы для переноса n дисков.
func Hanoi(n int, from, to, via string) []string {
	// TODO: реализуй
	return nil
}

// Power возводит x в целую степень n.
func Power(x float64, n int) float64 {
	// TODO: реализуй
	return 0
}
