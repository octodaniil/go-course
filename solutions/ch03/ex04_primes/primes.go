// Упражнение 3.4 — Простые числа
//
// Эталонное решение.
package primes

// IsPrime проверяет число на простоту перебором делителей до √n.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n%2 == 0 {
		return n == 2
	}
	// Условие d*d <= n вместо d <= sqrt(n): без float и без math.Sqrt.
	// Проверяем только нечётные делители — вдвое меньше работы.
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// UpTo возвращает все простые числа от 2 до n включительно (решето Эратосфена).
func UpTo(n int) []int {
	res := []int{}
	if n < 2 {
		return res
	}
	// composite[i] == true, если i составное. Нулевое значение bool — false,
	// так что изначально все числа считаются «возможно простыми».
	composite := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		if composite[i] {
			// continue переходит к следующей итерации цикла.
			continue
		}
		res = append(res, i)
		// Начинаем вычёркивать с i*i: меньшие кратные уже вычеркнуты
		// меньшими простыми.
		for j := i * i; j <= n; j += i {
			composite[j] = true
		}
	}
	return res
}

// Nth возвращает n-е простое число (Nth(1) == 2). Для n < 1 — 0.
func Nth(n int) int {
	if n < 1 {
		return 0
	}
	// Бесконечный цикл с выходом через return: заранее неизвестно,
	// сколько чисел придётся проверить.
	count := 0
	for x := 2; ; x++ {
		if IsPrime(x) {
			count++
			if count == n {
				return x
			}
		}
	}
}
