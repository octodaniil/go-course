// Упражнение 10.9 — Свой метод Is и ошибки Close (решение)
package customis

import (
	"errors"
	"fmt"
	"io"
)

// Классы ошибок.
var (
	ErrNotFound  = errors.New("not found")
	ErrRetryable = errors.New("retryable")
)

// StatusError — ошибка с кодом HTTP-статуса.
type StatusError struct {
	Op   string
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s: status %d", e.Op, e.Code)
}

// Is сообщает errors.Is, каким целям соответствует ошибка.
//
// Метод поверхностный: сравнивает только сам e с target. Обход цепочки
// (Unwrap) выполняет errors.Is, вызывая Is у каждого элемента.
func (e *StatusError) Is(target error) bool {
	// Сравнение с «шаблоном» по коду.
	if t, ok := target.(*StatusError); ok {
		return t.Code == e.Code
	}
	// Классы ошибок: sentinel-значения сравниваем по идентичности.
	switch target {
	case ErrNotFound:
		return e.Code == 404
	case ErrRetryable:
		return e.Code == 429 || e.Code >= 500
	}
	return false
}

// CopyAndClose копирует src в dst и закрывает dst, не теряя ошибку Close.
//
// err — именованный результат: только так отложенная функция может
// изменить возвращаемое значение после return.
func CopyAndClose(dst io.WriteCloser, src io.Reader) (n int64, err error) {
	defer func() {
		// Close вызывается всегда. Его ошибку возвращаем, только если более
		// ранней (и более важной) ошибки записи не было.
		if cerr := dst.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close: %w", cerr)
		}
	}()
	return io.Copy(dst, src)
}
