// Упражнение 4.4 — Замыкания
//
// Замыкание — функция, которая «захватывает» переменные из окружающей
// области видимости и продолжает видеть их даже после выхода из неё.
//
// 1. Counter() func() int — каждый вызов возвращённой функции даёт
// 1, 2, 3, ... Разные счётчики независимы.
//
// 2. Account(initial int) (deposit func(int) int, balance func() int) —
// «банковский счёт»: deposit(x) прибавляет x к балансу и возвращает новый
// баланс, balance() возвращает текущий. Обе функции работают с ОДНИМ
// балансом; разные счета независимы.
//
// 3. Fib() func() int — генератор Фибоначчи: 0, 1, 1, 2, 3, 5, 8, ...
//
// 4. Multipliers(n int) []func(int) int — срез из n функций, i-я из которых
// умножает аргумент на i: Multipliers(5)[3](10) == 30.
//
// 5. Once(f func() int) func() int — функция, которая вызывает f только
// ОДИН раз (при первом вызове), а потом возвращает запомненный результат.
// Сама Once вызывать f не должна.
//
// Проверка: go test ./exercises/ch04/ex04_closures
//
// Подсказка: состояние замыкания — это локальная переменная внешней функции:
//
//	func Counter() func() int {
//		n := 0
//		return func() int { ... n ... }
//	}
//
// Подсказка: в Multipliers подумай, какую переменную захватывает замыкание
// в цикле (и чем Go 1.22 отличается от старых версий — см. главу 3).
package closures

// Counter возвращает счётчик.
func Counter() func() int {
	// TODO: реализуй
	return func() int { return 0 }
}

// Account возвращает две функции, разделяющие один баланс.
func Account(initial int) (deposit func(int) int, balance func() int) {
	// TODO: реализуй
	return func(int) int { return 0 }, func() int { return 0 }
}

// Fib возвращает генератор чисел Фибоначчи.
func Fib() func() int {
	// TODO: реализуй
	return func() int { return -1 }
}

// Multipliers возвращает n функций; i-я умножает аргумент на i.
func Multipliers(n int) []func(int) int {
	// TODO: реализуй
	return nil
}

// Once возвращает функцию, которая вызывает f только один раз.
func Once(f func() int) func() int {
	// TODO: реализуй
	return func() int { return 0 }
}
