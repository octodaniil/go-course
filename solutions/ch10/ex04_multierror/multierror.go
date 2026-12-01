// Упражнение 10.4 — Несколько ошибок сразу (эталонное решение)
package multierror

import (
	"errors"
	"fmt"
	"strings"
)

// FieldError — ошибка одного поля.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason }

// Form — данные формы.
type Form struct {
	Login    string
	Password string
	Email    string
	Age      int
}

// ValidateAll проверяет ВСЕ поля и возвращает все ошибки разом, чтобы
// пользователь мог исправить форму за один раз.
func ValidateAll(f Form) error {
	var errs []error
	if len(f.Login) < 3 {
		errs = append(errs, &FieldError{"login", "too short"})
	}
	if len(f.Password) < 8 {
		errs = append(errs, &FieldError{"password", "too short"})
	} else if strings.Contains(strings.ToLower(f.Password), strings.ToLower(f.Login)) && f.Login != "" {
		errs = append(errs, &FieldError{"password", "contains login"})
	}
	if !strings.Contains(f.Email, "@") {
		errs = append(errs, &FieldError{"email", "invalid"})
	}
	if f.Age < 18 {
		errs = append(errs, &FieldError{"age", "must be adult"})
	}
	// errors.Join возвращает nil, если все аргументы nil (или их нет), —
	// поэтому отдельная проверка len(errs) == 0 не нужна.
	return errors.Join(errs...)
}

// Fields возвращает имена всех полей с ошибками, найденных в дереве ошибок.
//
// errors.As находит только ПЕРВОЕ совпадение, поэтому для сбора всех
// обходим дерево сами: у ошибки может быть Unwrap() error (одна причина,
// fmt.Errorf с одним %w) или Unwrap() []error (errors.Join, fmt.Errorf с
// несколькими %w).
func Fields(err error) []string {
	var fields []string
	var walk func(error)
	walk = func(err error) {
		if err == nil {
			return
		}
		if fe, ok := err.(*FieldError); ok {
			fields = append(fields, fe.Field)
		}
		switch u := err.(type) {
		case interface{ Unwrap() error }:
			walk(u.Unwrap())
		case interface{ Unwrap() []error }:
			for _, e := range u.Unwrap() {
				walk(e)
			}
		}
	}
	walk(err)
	return fields
}

// Submit валидирует форму и оборачивает ошибку контекстом.
func Submit(f Form) error {
	if err := ValidateAll(f); err != nil {
		return fmt.Errorf("submit %s: %w", f.Login, err)
	}
	return nil
}
