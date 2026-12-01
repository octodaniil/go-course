// Упражнение 19.5 — Мини-слой валидации (решение)
package validation

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// FieldError — ошибка конкретного поля.
type FieldError struct {
	Field   string
	Message string
}

// ValidationErrors — список ошибок валидации. Реализует error.
type ValidationErrors []FieldError

func (ve ValidationErrors) Error() string {
	var b strings.Builder
	for i, fe := range ve {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(fe.Field)
		b.WriteString(": ")
		b.WriteString(fe.Message)
	}
	return b.String()
}

// Fields возвращает ошибки в виде map поле → сообщение.
func (ve ValidationErrors) Fields() map[string]string {
	m := make(map[string]string, len(ve))
	for _, fe := range ve {
		m[fe.Field] = fe.Message
	}
	return m
}

// Validator накапливает ошибки.
type Validator struct {
	errs   ValidationErrors
	failed map[string]bool // поля, по которым ошибка уже есть
}

// New создаёт пустой валидатор.
func New() *Validator {
	return &Validator{failed: make(map[string]bool)}
}

// Valid сообщает, что ошибок пока нет.
func (v *Validator) Valid() bool { return len(v.errs) == 0 }

// Err возвращает nil или ValidationErrors.
//
// Явная проверка длины обязательна: если вернуть v.errs (nil-срез типа
// ValidationErrors) как error, получится интерфейс с типом и nil-значением,
// который != nil. Это знаменитая ловушка «typed nil».
func (v *Validator) Err() error {
	if len(v.errs) == 0 {
		return nil
	}
	return v.errs
}

// Check добавляет ошибку msg для field, если ok == false.
// Все остальные правила выражены через Check.
func (v *Validator) Check(ok bool, field, msg string) {
	if ok || v.failed[field] {
		return
	}
	v.failed[field] = true
	v.errs = append(v.errs, FieldError{Field: field, Message: msg})
}

// Required — значение не пустое (после обрезки пробелов).
func (v *Validator) Required(field, value string) {
	v.Check(strings.TrimSpace(value) != "", field, "обязательное поле")
}

// MinLen — не меньше n рун.
func (v *Validator) MinLen(field, value string, n int) {
	v.Check(utf8.RuneCountInString(value) >= n, field, "минимум "+strconv.Itoa(n)+" символов")
}

// MaxLen — не больше n рун.
func (v *Validator) MaxLen(field, value string, n int) {
	v.Check(utf8.RuneCountInString(value) <= n, field, "максимум "+strconv.Itoa(n)+" символов")
}

// Email — простая проверка формата email. Полная проверка по RFC 5322
// бессмысленна: единственный надёжный способ — отправить письмо.
func (v *Validator) Email(field, value string) {
	v.Check(isEmail(value), field, "некорректный email")
}

func isEmail(s string) bool {
	if strings.ContainsAny(s, " \t\n") {
		return false
	}
	local, domain, ok := strings.Cut(s, "@")
	return ok && local != "" && domain != "" &&
		!strings.Contains(domain, "@") && strings.Contains(domain, ".")
}

// Range — lo <= n <= hi.
func (v *Validator) Range(field string, n, lo, hi int) {
	v.Check(n >= lo && n <= hi, field, "должно быть от "+strconv.Itoa(lo)+" до "+strconv.Itoa(hi))
}

// OneOf — value входит в allowed.
func (v *Validator) OneOf(field, value string, allowed ...string) {
	v.Check(slices.Contains(allowed, value), field, "допустимые значения: "+strings.Join(allowed, ", "))
}

// SignupRequest — данные формы регистрации.
type SignupRequest struct {
	Name        string
	Email       string
	Password    string
	Age         int
	Role        string
	AcceptTerms bool
}

// ValidateSignup проверяет запрос регистрации.
func ValidateSignup(r SignupRequest) error {
	v := New()
	v.Required("name", r.Name)
	v.MaxLen("name", r.Name, 50)
	v.Required("email", r.Email)
	v.Email("email", r.Email)
	v.MinLen("password", r.Password, 8)
	v.Range("age", r.Age, 18, 120)
	v.OneOf("role", r.Role, "user", "admin")
	v.Check(r.AcceptTerms, "accept_terms", "необходимо принять условия")
	return v.Err()
}
