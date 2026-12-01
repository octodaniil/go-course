// Упражнение 4.6 — defer, panic и recover
//
// 1. SafeCall(f func()) error — вызвать f. Если f паникует, перехватить
// панику и вернуть ошибку с текстом "паника: <значение>"
// (panic("x") → "паника: x", panic(42) → "паника: 42"). Без паники — nil.
//
// 2. SafeDiv(a, b int) (int, error) — a / b; при делении на ноль вернуть
// (0, ошибка), а не упасть. Текст ошибки должен содержать сообщение
// рантайма "divide by zero". Подсказка: используй SafeCall.
//
// 3. Trace(log *[]string, name string) func() — сразу дописать в *log
// строку "вход: name" и вернуть функцию, которая допишет "выход: name".
// Использование:
//
//	func work() {
//		defer Trace(&log, "work")()
//		...
//	}
//
// 4. DeferOrder(n int) []int — внутри цикла for i := range n отложи (defer)
// функцию, дописывающую i в именованный результат. Сама функция пусть
// делает return nil. Что вернётся? DeferOrder(4) == [3 2 1 0].
//
// 5. DoubleOnReturn(x int) int — вернуть x оператором return x, но так,
// чтобы отложенная функция удвоила результат: DoubleOnReturn(21) == 42.
//
// Проверка: go test ./exercises/ch04/ex06_safecall
//
// Подсказка: recover() работает только в отложенной функции:
//
//	defer func() {
//		if r := recover(); r != nil { ... }
//	}()
//
// Подсказка: чтобы defer мог изменить возвращаемое значение, результат
// должен быть ИМЕНОВАННЫМ: func f() (err error).
// Подсказка: fmt.Errorf("паника: %v", r) создаёт ошибку с нужным текстом.
package safecall

// SafeCall вызывает f и превращает панику в обычную ошибку.
func SafeCall(f func()) (err error) {
	// TODO: реализуй
	return nil
}

// SafeDiv делит a на b; деление на ноль превращается в ошибку.
func SafeDiv(a, b int) (q int, err error) {
	// TODO: реализуй
	return 0, nil
}

// Trace записывает вход сразу и возвращает функцию, записывающую выход.
func Trace(log *[]string, name string) func() {
	// TODO: реализуй
	return func() {}
}

// DeferOrder демонстрирует порядок выполнения отложенных вызовов.
func DeferOrder(n int) (res []int) {
	// TODO: реализуй
	return nil
}

// DoubleOnReturn возвращает x, но отложенная функция удваивает результат.
func DoubleOnReturn(x int) (result int) {
	// TODO: реализуй
	return 0
}
