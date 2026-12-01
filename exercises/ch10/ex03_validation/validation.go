// Упражнение 10.3 — Собственный тип ошибки
//
// Тип ValidationError{Field, Reason} описывает, какое поле не прошло проверку.
//
// Error() у *ValidationError возвращает "invalid <Field>: <Reason>", например
// "invalid email: must contain @".
//
// ValidateUser(u) проверяет поля по порядку и возвращает ПЕРВУЮ ошибку
// типа *ValidationError (или nil):
//   - Name пустое или из одних пробелов -> Field "name", Reason "must not be empty";
//   - Name длиннее 50 символов (рун!)    -> "name", "too long";
//   - Email без '@'                      -> "email", "must contain @";
//   - Age < 0 или > 150                  -> "age", "must be between 0 and 150".
//
// Register(u) вызывает ValidateUser и оборачивает ошибку:
//
//	register "Иван": invalid email: must contain @
//
// FieldOf(err) — имя поля из *ValidationError где угодно в цепочке
// обёрток; если такой ошибки нет (или err == nil) — "".
//
// Подсказка: errors.As(err, &ve), где var ve *ValidationError.
// Подсказка: тип результата ValidateUser — error. При успехе верни литерал
// nil, а не nil-указатель *ValidationError (почему — см. главу).
// Подсказка: utf8.RuneCountInString, strings.TrimSpace.
package validation

// ValidationError описывает, какое поле и почему не прошло проверку.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	// TODO: реализуй
	return ""
}

// User — данные регистрации.
type User struct {
	Name  string
	Email string
	Age   int
}

// ValidateUser возвращает первую найденную ошибку или nil.
func ValidateUser(u User) error {
	// TODO: реализуй
	return nil
}

// Register проверяет пользователя и добавляет контекст к ошибке.
func Register(u User) error {
	// TODO: реализуй
	return nil
}

// FieldOf достаёт имя поля из *ValidationError в цепочке.
func FieldOf(err error) string {
	// TODO: реализуй
	return ""
}
