// Упражнение 10.7 — Повтор временных ошибок (эталонное решение)
package retry

import (
	"errors"
	"fmt"
)

// ErrInvalidAttempts — недопустимое число попыток.
var ErrInvalidAttempts = errors.New("attempts must be positive")

// TempError помечает ошибку как временную (сеть моргнула, таймаут и т.п.).
type TempError struct {
	Err error
}

func (e *TempError) Error() string   { return "temporary: " + e.Err.Error() }
func (e *TempError) Unwrap() error   { return e.Err }
func (e *TempError) Temporary() bool { return true }

// Temporary оборачивает err в *TempError.
func Temporary(err error) error {
	if err == nil {
		return nil
	}
	return &TempError{Err: err}
}

// IsTemporary сообщает, временная ли ошибка. Проверяем ПОВЕДЕНИЕ
// (наличие метода Temporary() bool), а не конкретный тип: так подходят и
// наши *TempError, и любые чужие типы с таким методом.
func IsTemporary(err error) bool {
	var t interface{ Temporary() bool }
	return errors.As(err, &t) && t.Temporary()
}

// Retry вызывает f до attempts раз, пока она возвращает временные ошибки.
// sleep вызывается между попытками с номером только что неудавшейся попытки
// (в тестах — заглушка, в реальном коде — пауза с экспоненциальным ростом).
func Retry(attempts int, sleep func(attempt int), f func(attempt int) error) error {
	if attempts < 1 {
		return ErrInvalidAttempts
	}
	var errs []error
	for attempt := 1; attempt <= attempts; attempt++ {
		err := f(attempt)
		if err == nil {
			return nil
		}
		if !IsTemporary(err) {
			// Постоянную ошибку повторять бессмысленно.
			return fmt.Errorf("attempt %d: %w", attempt, err)
		}
		errs = append(errs, err)
		if attempt < attempts && sleep != nil {
			sleep(attempt)
		}
	}
	// Сохраняем ВСЕ ошибки: errors.Is найдёт любую из них.
	return fmt.Errorf("all %d attempts failed: %w", attempts, errors.Join(errs...))
}
