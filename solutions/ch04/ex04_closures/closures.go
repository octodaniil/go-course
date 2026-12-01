// Упражнение 4.4 — Замыкания
//
// Эталонное решение.
package closures

// Counter возвращает счётчик: каждый вызов возвращает 1, 2, 3, ...
func Counter() func() int {
	// n живёт не на стеке Counter, а «переезжает» в кучу (escape analysis),
	// потому что на неё ссылается замыкание, пережившее вызов Counter.
	n := 0
	return func() int {
		n++
		return n
	}
}

// Account возвращает две функции, разделяющие ОДНУ переменную balance.
func Account(initial int) (deposit func(int) int, balance func() int) {
	// Обе функции захватывают одну и ту же переменную — не копию.
	// Именно поэтому изменение через deposit видно через balance.
	b := initial
	deposit = func(amount int) int {
		b += amount
		return b
	}
	balance = func() int { return b }
	return deposit, balance
}

// Fib возвращает генератор чисел Фибоначчи: 0, 1, 1, 2, 3, 5, ...
func Fib() func() int {
	a, b := 0, 1
	return func() int {
		res := a
		// Множественное присваивание: правая часть вычисляется полностью
		// до присваивания, поэтому временная переменная не нужна.
		a, b = b, a+b
		return res
	}
}

// Multipliers возвращает n функций; i-я умножает аргумент на i.
func Multipliers(n int) []func(int) int {
	res := make([]func(int) int, 0, max(n, 0))
	for i := range n {
		// С Go 1.22 у каждой итерации СВОЯ переменная i, и каждое замыкание
		// захватывает свою копию. До Go 1.22 все замыкания разделили бы одну
		// i и умножали бы на n — классическая ловушка. Старое лекарство —
		// строчка i := i в теле цикла.
		res = append(res, func(x int) int { return x * i })
	}
	return res
}

// Once возвращает функцию, которая вызывает f только при первом вызове,
// а дальше возвращает сохранённый результат.
//
// Примечание: эта версия НЕ безопасна для одновременного вызова из
// нескольких горутин. В стандартной библиотеке для этого есть
// sync.Once и sync.OnceValue (глава про sync).
func Once(f func() int) func() int {
	var (
		done   bool
		result int
	)
	return func() int {
		if !done {
			result = f()
			done = true
		}
		return result
	}
}
