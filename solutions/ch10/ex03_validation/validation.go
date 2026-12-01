// Упражнение 10.3 — Собственный тип ошибки (эталонное решение)
package validation

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidationError описывает, какое поле и почему не прошло проверку.
// Собственный тип нужен, когда вызывающему коду важны ДАННЫЕ об ошибке
// (например, чтобы подсветить поле в форме), а не только факт ошибки.
type ValidationError struct {
	Field  string
	Reason string
}

// Error реализуем на указателе: возвращаем *ValidationError, и вызывающий
// код ищет её через errors.As(err, &ve) с ve типа *ValidationError.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// User — данные регистрации.
type User struct {
	Name  string
	Email string
	Age   int
}

// ValidateUser возвращает первую найденную ошибку или nil.
// Важно: тип результата — error, а не *ValidationError, и при успехе мы
// возвращаем литерал nil (см. ловушку typed nil в главе).
func ValidateUser(u User) error {
	switch {
	case strings.TrimSpace(u.Name) == "":
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	case utf8.RuneCountInString(u.Name) > 50:
		return &ValidationError{Field: "name", Reason: "too long"}
	case !strings.Contains(u.Email, "@"):
		return &ValidationError{Field: "email", Reason: "must contain @"}
	case u.Age < 0 || u.Age > 150:
		return &ValidationError{Field: "age", Reason: "must be between 0 and 150"}
	}
	return nil
}

// Register проверяет пользователя и добавляет контекст к ошибке.
func Register(u User) error {
	if err := ValidateUser(u); err != nil {
		return fmt.Errorf("register %q: %w", u.Name, err)
	}
	return nil
}

// FieldOf достаёт имя поля из любой ошибки в цепочке. Если в цепочке нет
// *ValidationError — возвращает "".
func FieldOf(err error) string {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return ve.Field
	}
	return ""
}
