// Упражнение 10.7 — Повтор временных ошибок
//
// Сетевые операции часто падают временно — такие ошибки имеет смысл повторить,
// а постоянные (неверный пароль) — нет.
//
// TempError{Err} — обёртка, помечающая ошибку временной:
//   - Error() == "temporary: " + Err.Error();
//   - Unwrap() возвращает Err;
//   - Temporary() bool возвращает true.
//
// Temporary(err) оборачивает err в *TempError (для nil возвращает nil).
//
// IsTemporary(err) — true, если где-то в цепочке есть ошибка с методом
// Temporary() bool, и он вернул true. Подходят ЛЮБЫЕ типы с таким
// методом, не только *TempError.
//
// Retry(attempts, sleep, f) вызывает f(1), f(2), ... :
//   - attempts < 1 — сразу ErrInvalidAttempts, f не вызывается;
//   - f вернула nil — Retry возвращает nil;
//   - f вернула НЕвременную ошибку — сразу "attempt <n>: <ошибка>" (через %w);
//   - временную — между попытками вызывается sleep(n) (если sleep != nil;
//     после последней попытки — не вызывается), затем следующая попытка;
//   - все попытки неудачны — "all <attempts> attempts failed: <все ошибки>",
//     где все ошибки объединены через errors.Join и обёрнуты через %w.
//
// Подсказка: errors.As умеет искать не только конкретный тип, но и интерфейс:
//
//	var t interface{ Temporary() bool }
//	errors.As(err, &t)
package retry

import "errors"

// ErrInvalidAttempts — недопустимое число попыток.
var ErrInvalidAttempts = errors.New("attempts must be positive")

// TempError помечает ошибку как временную.
type TempError struct {
	Err error
}

func (e *TempError) Error() string {
	// TODO: реализуй
	return ""
}

func (e *TempError) Unwrap() error {
	// TODO: реализуй
	return nil
}

func (e *TempError) Temporary() bool {
	// TODO: реализуй
	return false
}

// Temporary оборачивает err в *TempError.
func Temporary(err error) error {
	// TODO: реализуй
	return nil
}

// IsTemporary сообщает, временная ли ошибка.
func IsTemporary(err error) bool {
	// TODO: реализуй
	return false
}

// Retry повторяет f, пока она возвращает временные ошибки.
func Retry(attempts int, sleep func(attempt int), f func(attempt int) error) error {
	// TODO: реализуй
	return nil
}
