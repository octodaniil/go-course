// Упражнение 4.5 — Рекурсия и мемоизация
//
// Эталонное решение.
package recursion

import "fmt"

// Memoize возвращает версию f, которая запоминает уже посчитанные результаты.
func Memoize(f func(int) int) func(int) int {
	// Кэш живёт в замыкании: у каждого вызова Memoize — свой.
	cache := map[int]int{}
	return func(x int) int {
		// «comma ok»: ok == true, если ключ уже есть в map.
		if v, ok := cache[x]; ok {
			return v
		}
		v := f(x)
		cache[x] = v
		return v
	}
}

// Fib возвращает n-е число Фибоначчи (Fib(0) == 0, Fib(1) == 1).
func Fib(n int) int {
	// Чтобы анонимная функция могла вызвать саму себя, переменную нужно
	// объявить ДО присваивания: внутри литерала функции имя fib уже видно.
	var fib func(int) int
	fib = Memoize(func(k int) int {
		if k < 2 {
			return k
		}
		// Рекурсивные вызовы идут через мемоизированную fib, поэтому
		// каждое значение считается один раз: O(n) вместо O(φ^n).
		return fib(k-1) + fib(k-2)
	})
	return fib(n)
}

// Hanoi возвращает ходы для переноса n дисков со стержня from на стержень to
// через вспомогательный via. Ход записывается как "A->C".
func Hanoi(n int, from, to, via string) []string {
	if n <= 0 {
		// База рекурсии: переносить нечего.
		return nil
	}
	// Перенести n-1 диск на вспомогательный, самый большой — на цель,
	// потом n-1 диск с вспомогательного на цель.
	moves := Hanoi(n-1, from, via, to)
	moves = append(moves, fmt.Sprintf("%s->%s", from, to))
	moves = append(moves, Hanoi(n-1, via, to, from)...)
	return moves
}

// Power возводит x в целую степень n быстрым возведением (O(log n) умножений).
func Power(x float64, n int) float64 {
	if n < 0 {
		return 1 / Power(x, -n)
	}
	if n == 0 {
		return 1
	}
	// x^n = (x^(n/2))^2 для чётных n и x * x^(n-1) для нечётных.
	half := Power(x, n/2)
	if n%2 == 0 {
		return half * half
	}
	return half * half * x
}
