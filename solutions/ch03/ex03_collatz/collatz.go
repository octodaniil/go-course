// Упражнение 3.3 — Гипотеза Коллатца
//
// Эталонное решение.
package collatz

// next возвращает следующий член последовательности.
func next(n int) int {
	if n%2 == 0 {
		return n / 2
	}
	return 3*n + 1
}

// Steps возвращает число шагов, за которое n дойдёт до 1.
// Для n <= 0 возвращает -1.
func Steps(n int) int {
	if n <= 0 {
		return -1
	}
	// for с одним условием — аналог while из других языков.
	steps := 0
	for n != 1 {
		n = next(n)
		steps++
	}
	return steps
}

// Longest находит среди 1..limit число с самой длинной последовательностью.
// При равенстве побеждает меньшее число. Для limit < 1 — (0, -1).
func Longest(limit int) (start, steps int) {
	start, steps = 0, -1
	for i := 1; i <= limit; i++ {
		// Строгое > (а не >=) оставляет первое, то есть меньшее, число.
		if s := Steps(i); s > steps {
			start, steps = i, s
		}
	}
	return start, steps
}

// Peak возвращает максимальное значение, которого достигает
// последовательность, начатая с n. Для n <= 0 — 0.
func Peak(n int) int {
	if n <= 0 {
		return 0
	}
	peak := n
	// Классический for с инициализацией, условием и шагом. Шаг здесь —
	// не i++, а вычисление следующего члена: «шаг» может быть любым выражением.
	for x := n; x != 1; x = next(x) {
		peak = max(peak, x)
	}
	return peak
}
