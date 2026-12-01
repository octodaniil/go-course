// Упражнение 10.6 — Ловушка typed nil
//
// Проверки (тип Check) возвращают конкретный тип *CheckError, а наружу
// нужно отдать интерфейс error. Если положить nil-указатель *CheckError в
// интерфейс error, получится НЕ nil: у интерфейса будет тип (*CheckError),
// и проверка err != nil вернёт true. Твоя задача — не попасться.
//
// Готовые проверки NotEmpty, MaxLen(n), ASCII уже написаны.
//
// Реализуй:
//   - AsError(e *CheckError) error — nil-указатель превращается в настоящий
//     nil, иначе возвращается сам e;
//   - FirstFailing(s, checks...) error — вызывает проверки по порядку и
//     возвращает первую ошибку; остальные проверки после неё НЕ вызываются;
//     если все прошли (или проверок нет) — настоящий nil;
//   - Validate(login) error — FirstFailing с проверками NotEmpty, MaxLen(16), ASCII;
//   - CountFailed(s, checks...) int — сколько проверок не прошло.
//
// Пример ловушки (так делать НЕЛЬЗЯ):
//
//	func bad(s string) error {
//		var e *CheckError
//		if s == "" {
//			e = &CheckError{"not-empty", "string is empty"}
//		}
//		return e // при s != "" вернёт error с типом *CheckError и значением nil
//	}
package typednil

import (
	"strings"
	"unicode"
)

// CheckError — ошибка одной проверки.
type CheckError struct {
	Check string
	Msg   string
}

func (e *CheckError) Error() string { return e.Check + ": " + e.Msg }

// Check — проверка строки.
type Check func(s string) *CheckError

// NotEmpty проверяет, что строка не пустая.
func NotEmpty(s string) *CheckError {
	if strings.TrimSpace(s) == "" {
		return &CheckError{"not-empty", "string is empty"}
	}
	return nil
}

// MaxLen проверяет длину строки в байтах.
func MaxLen(n int) Check {
	return func(s string) *CheckError {
		if len(s) > n {
			return &CheckError{"max-len", "string is too long"}
		}
		return nil
	}
}

// ASCII проверяет, что в строке только ASCII-символы.
func ASCII(s string) *CheckError {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return &CheckError{"ascii", "non-ascii character"}
		}
	}
	return nil
}

// AsError безопасно превращает *CheckError в error.
func AsError(e *CheckError) error {
	// TODO: реализуй
	return &CheckError{}
}

// FirstFailing возвращает первую ошибку проверок или nil.
func FirstFailing(s string, checks ...Check) error {
	// TODO: реализуй
	return &CheckError{}
}

// Validate проверяет логин.
func Validate(login string) error {
	// TODO: реализуй
	return &CheckError{}
}

// CountFailed считает, сколько проверок не прошло.
func CountFailed(s string, checks ...Check) int {
	// TODO: реализуй
	return -1
}
