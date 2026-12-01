// Упражнение 10.9 — Свой метод Is и ошибки Close
//
// Часть 1. StatusError — ошибка HTTP-вызова с кодом статуса.
//
//   - Error() возвращает "<Op>: status <Code>", например "get /users/7: status 404".
//   - Is(target error) bool — научи errors.Is трём вещам:
//   - если target — *StatusError, ошибки равны, когда совпадают коды
//     (Op не важен): errors.Is(err, &StatusError{Code: 404}) истинно для
//     любой ошибки 404;
//   - target == ErrNotFound — истина для кода 404;
//   - target == ErrRetryable — истина для 429 и для всех кодов >= 500.
//     Во всех остальных случаях — false. Метод должен быть ПОВЕРХНОСТНЫМ:
//     не вызывай Unwrap и не обходи цепочку — это сделает errors.Is.
//
// Часть 2. CopyAndClose(dst, src) копирует src в dst (io.Copy) и ВСЕГДА
// закрывает dst ровно один раз. Возвращает число скопированных байт и ошибку:
//
//   - если упала запись — вернуть её (ошибка Close в этом случае не важна);
//   - если запись прошла, а Close вернул ошибку — вернуть её, обёрнутую как
//     "close: <ошибка>" (через %w);
//   - иначе nil.
//
// Подсказка: именованные результаты + defer func() { ... }() (раздел 10.13).
package customis

import (
	"errors"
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
	// TODO: реализуй
	return ""
}

// Is сообщает errors.Is, каким целям соответствует ошибка.
func (e *StatusError) Is(target error) bool {
	// TODO: реализуй
	return false
}

// CopyAndClose копирует src в dst и закрывает dst, не теряя ошибку Close.
func CopyAndClose(dst io.WriteCloser, src io.Reader) (n int64, err error) {
	// TODO: реализуй
	return 0, nil
}
