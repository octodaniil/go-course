// Упражнение 10.5 — panic и recover
//
// PanicError{Value} — ошибка, в которую превращена паника:
//   - Error() возвращает "panic: <Value>" (форматирование через %v);
//   - Unwrap() возвращает Value, если это error, иначе nil — тогда
//     errors.Is/As «видят» ошибку, с которой паниковали.
//
// SafeCall(f) вызывает f и возвращает её ошибку; если f запаниковала —
// возвращает *PanicError с переданным в panic значением.
//
// SafeGo(fs...) запускает все функции ПАРАЛЛЕЛЬНО (по горутине на функцию),
// дожидается всех и возвращает срез ошибок в том же порядке, что и fs.
// Паника в любой горутине должна превратиться в *PanicError, а не уронить
// программу.
//
// MustPositive(n) возвращает n, если n > 0, иначе паникует со строкой
// "MustPositive: <n> is not positive".
//
// Подсказка: recover() работает только внутри deferred-функции и только в
// той горутине, где произошла паника.
// Подсказка: чтобы deferred-функция могла изменить результат, он должен
// быть именованным: func SafeCall(f func() error) (err error).
// Подсказка: для ожидания горутин — sync.WaitGroup; каждая горутина пишет в
// свой элемент заранее созданного среза, поэтому мьютекс не нужен.
package safecall

// PanicError — ошибка, в которую превращена паника.
type PanicError struct {
	Value any
}

func (e *PanicError) Error() string {
	// TODO: реализуй
	return ""
}

func (e *PanicError) Unwrap() error {
	// TODO: реализуй
	return nil
}

// SafeCall вызывает f и превращает панику в *PanicError.
func SafeCall(f func() error) (err error) {
	// TODO: реализуй
	return nil
}

// SafeGo запускает функции параллельно и собирает их ошибки по порядку.
func SafeGo(fs ...func() error) []error {
	// TODO: реализуй
	return make([]error, len(fs))
}

// MustPositive возвращает n или паникует, если n <= 0.
func MustPositive(n int) int {
	// TODO: реализуй
	return 0
}
