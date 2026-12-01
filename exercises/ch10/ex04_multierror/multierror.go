// Упражнение 10.4 — Несколько ошибок сразу
//
// Проверяя форму, неудобно сообщать только о первой ошибке — лучше вернуть
// все сразу. В Go 1.20+ для этого есть errors.Join.
//
// FieldError{Field, Reason}: Error() возвращает "<Field>: <Reason>".
//
// ValidateAll(f) проверяет ВСЕ поля в таком порядке и объединяет ошибки
// через errors.Join (если ошибок нет — возвращает nil):
//   - len(Login) < 3                         -> login: too short
//   - len(Password) < 8                      -> password: too short
//   - иначе, если пароль содержит логин (без учёта регистра, логин не пустой)
//     -> password: contains login
//   - в Email нет '@'                         -> email: invalid
//   - Age < 18                                -> age: must be adult
//
// Fields(err) — имена полей ВСЕХ *FieldError в дереве ошибок, в порядке
// обхода в глубину (сначала сама ошибка, потом её «дети» по порядку).
// errors.As тут не поможет — он находит только первую. Ошибка может иметь
// метод Unwrap() error (fmt.Errorf с одним %w) или Unwrap() []error
// (errors.Join, fmt.Errorf с несколькими %w).
//
// Submit(f) — ValidateAll с контекстом: "submit <Login>: <ошибка>".
//
// Подсказка: проверить наличие метода можно утверждением типа к анонимному
// интерфейсу: if u, ok := err.(interface{ Unwrap() []error }); ok { ... }
package multierror

// FieldError — ошибка одного поля.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	// TODO: реализуй
	return ""
}

// Form — данные формы.
type Form struct {
	Login    string
	Password string
	Email    string
	Age      int
}

// ValidateAll проверяет все поля и возвращает все ошибки разом.
func ValidateAll(f Form) error {
	// TODO: реализуй
	return nil
}

// Fields возвращает имена всех полей с ошибками в дереве ошибок.
func Fields(err error) []string {
	// TODO: реализуй
	return nil
}

// Submit валидирует форму и оборачивает ошибку контекстом.
func Submit(f Form) error {
	// TODO: реализуй
	return nil
}
