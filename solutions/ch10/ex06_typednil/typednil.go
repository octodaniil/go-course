// Упражнение 10.6 — Ловушка typed nil (эталонное решение)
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

// Check — проверка строки. Возвращает конкретный тип *CheckError
// (так часто бывает в старом коде или сгенерированных API).
type Check func(s string) *CheckError

// NotEmpty, MaxLen и ASCII — готовые проверки.
func NotEmpty(s string) *CheckError {
	if strings.TrimSpace(s) == "" {
		return &CheckError{"not-empty", "string is empty"}
	}
	return nil
}

func MaxLen(n int) Check {
	return func(s string) *CheckError {
		if len(s) > n {
			return &CheckError{"max-len", "string is too long"}
		}
		return nil
	}
}

func ASCII(s string) *CheckError {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return &CheckError{"ascii", "non-ascii character"}
		}
	}
	return nil
}

// AsError безопасно превращает *CheckError в error.
//
// Наивное `return e` при e == nil вернёт НЕ nil-интерфейс, а интерфейс
// с типом *CheckError и значением nil: такой err != nil! Поэтому nil-указатель
// явно превращаем в nil-интерфейс.
func AsError(e *CheckError) error {
	if e == nil {
		return nil
	}
	return e
}

// FirstFailing прогоняет проверки по порядку и возвращает первую ошибку.
func FirstFailing(s string, checks ...Check) error {
	for _, check := range checks {
		// Плохо было бы так:
		//   var e *CheckError
		//   for ... { if e = check(s); e != nil { break } }
		//   return e   // typed nil, если все проверки прошли!
		if e := check(s); e != nil {
			return e
		}
	}
	return nil // литерал nil — настоящий nil-интерфейс
}

// Validate — проверка логина: не пустой, не длиннее 16 байт, только ASCII.
func Validate(login string) error {
	return FirstFailing(login, NotEmpty, MaxLen(16), ASCII)
}

// CountFailed считает, сколько проверок не прошло.
func CountFailed(s string, checks ...Check) int {
	n := 0
	for _, check := range checks {
		// Сравниваем конкретный указатель с nil — здесь ловушки нет:
		// это не интерфейс.
		if check(s) != nil {
			n++
		}
	}
	return n
}
