// Упражнение 3.1 — FizzBuzz
//
// Эталонное решение.
package fizzbuzz

import "strconv"

// word возвращает слово для одного числа. Отдельная функция позволяет
// переиспользовать логику и в FizzBuzz, и в Count.
func word(i int) string {
	// switch без условия — аккуратная замена цепочке if/else if.
	// Проверка на 15 идёт ПЕРВОЙ: выполняется первый подходящий case.
	switch {
	case i%15 == 0:
		return "FizzBuzz"
	case i%3 == 0:
		return "Fizz"
	case i%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(i)
	}
}

// FizzBuzz возвращает последовательность от 1 до n.
func FizzBuzz(n int) []string {
	// Ёмкость заранее известна — выделяем память один раз.
	// max(n, 0) защищает от отрицательной ёмкости (make запаникует).
	res := make([]string, 0, max(n, 0))
	// Go 1.22+: range по целому числу перебирает 0..n-1.
	// Для n <= 0 цикл не выполнится ни разу.
	for i := range n {
		res = append(res, word(i+1))
	}
	return res
}

// Count считает, сколько раз среди 1..n встретились Fizz, Buzz и FizzBuzz.
func Count(n int) (fizz, buzz, fizzbuzz int) {
	for i := 1; i <= n; i++ {
		switch word(i) {
		case "Fizz":
			fizz++
		case "Buzz":
			buzz++
		case "FizzBuzz":
			fizzbuzz++
		}
	}
	return fizz, buzz, fizzbuzz
}
