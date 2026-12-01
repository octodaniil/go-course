// Упражнение 4.6 — defer, panic и recover
//
// Эталонное решение.
package safecall

import "fmt"

// SafeCall вызывает f и превращает панику в обычную ошибку.
func SafeCall(f func()) (err error) {
	// recover работает только внутри отложенной функции. Результат err
	// именованный — только так отложенная функция может поменять то,
	// что вернёт SafeCall.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паника: %v", r)
		}
	}()
	f()
	return nil
}

// SafeDiv делит a на b; деление на ноль превращается в ошибку.
func SafeDiv(a, b int) (q int, err error) {
	// Переиспользуем SafeCall: замыкание присваивает q, а паника
	// «integer divide by zero» станет ошибкой.
	// (В реальном коде проще и правильнее заранее проверить b == 0 —
	// recover не замена обычной проверке. Здесь это учебный пример.)
	err = SafeCall(func() { q = a / b })
	if err != nil {
		return 0, err
	}
	return q, nil
}

// Trace записывает "вход: name" сразу и возвращает функцию, которая
// запишет "выход: name". Использование: defer Trace(&log, "f")().
func Trace(log *[]string, name string) func() {
	// Аргументы defer (и само выражение Trace(...)) вычисляются в момент
	// выполнения defer, а не при выходе из функции. Поэтому «вход»
	// пишется сразу, а возвращённая функция откладывается до выхода.
	*log = append(*log, "вход: "+name)
	return func() {
		*log = append(*log, "выход: "+name)
	}
}

// DeferOrder демонстрирует порядок выполнения отложенных вызовов (LIFO).
func DeferOrder(n int) (res []int) {
	for i := range n {
		// С Go 1.22 у каждой итерации своя i, так что замыкание видит
		// правильное значение. Можно и явно: defer func(i int) {...}(i).
		defer func() { res = append(res, i) }()
	}
	// return nil присваивает res = nil, ПОТОМ выполняются defer-ы
	// в обратном порядке и дописывают n-1, ..., 0.
	return nil
}

// DoubleOnReturn возвращает x, но отложенная функция удваивает результат.
func DoubleOnReturn(x int) (result int) {
	defer func() { result *= 2 }()
	return x
}
