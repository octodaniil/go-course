// Упражнение 19.5 — Мини-слой валидации
//
// В реальном сервисе валидация входных данных живёт на границе (handler или
// начало service) и возвращает ВСЕ ошибки разом, чтобы клиент мог подсветить
// все неправильные поля формы. Сделаем маленький «накопительный» валидатор:
//
//	v := validation.New()
//	v.Required("name", req.Name)
//	v.Email("email", req.Email)
//	v.Range("age", req.Age, 18, 120)
//	if err := v.Err(); err != nil { ... } // err — ValidationErrors
//
// Правила:
//   - Каждый метод проверяет условие и при нарушении добавляет FieldError.
//   - На одно поле — не больше одной ошибки: если по полю уже есть ошибка,
//     последующие проверки этого поля ничего не добавляют.
//   - Ошибки хранятся в порядке добавления.
//   - Длины считаются в РУНАХ (utf8.RuneCountInString), а не в байтах.
//   - Required: строка после TrimSpace не пустая.
//   - Email: ровно одна '@', непустые части, в домене есть '.', нет пробелов.
//   - Range(field, n, lo, hi): lo <= n <= hi.
//   - OneOf(field, value, allowed...): value входит в allowed.
//   - Check(ok, field, msg): универсальное правило.
//   - Err() возвращает nil (НЕ типизированный nil!), если ошибок нет, иначе
//     ValidationErrors.
//
// ValidationErrors.Error() склеивает ошибки как "field: message; field2: message2".
// ValidationErrors.Fields() возвращает map[поле]сообщение — удобно отдавать в JSON.
//
// ValidateSignup проверяет SignupRequest в таком порядке полей:
//
//	name         — обязательно, не длиннее 50 рун
//	email        — обязательно, корректный email
//	password     — не короче 8 рун
//	age          — от 18 до 120
//	role         — "user" или "admin"
//	accept_terms — должно быть true
//
// Подсказка: вспомни главу об ошибках — почему `var ve ValidationErrors; return ve`
// при пустом ve даёт НЕ nil error.
package validation

// FieldError — ошибка конкретного поля.
type FieldError struct {
	Field   string
	Message string
}

// ValidationErrors — список ошибок валидации. Реализует error.
type ValidationErrors []FieldError

func (ve ValidationErrors) Error() string {
	// TODO: реализуй
	return ""
}

// Fields возвращает ошибки в виде map поле → сообщение.
func (ve ValidationErrors) Fields() map[string]string {
	// TODO: реализуй
	return nil
}

// Validator накапливает ошибки.
type Validator struct {
	// TODO: добавь поля
}

// New создаёт пустой валидатор.
func New() *Validator {
	// TODO: реализуй
	return &Validator{}
}

// Valid сообщает, что ошибок пока нет.
func (v *Validator) Valid() bool {
	// TODO: реализуй
	return false
}

// Err возвращает nil или ValidationErrors.
func (v *Validator) Err() error {
	// TODO: реализуй
	return nil
}

// Check добавляет ошибку msg для field, если ok == false.
func (v *Validator) Check(ok bool, field, msg string) {
	// TODO: реализуй
}

// Required — значение не пустое (после обрезки пробелов).
func (v *Validator) Required(field, value string) {
	// TODO: реализуй
}

// MinLen — не меньше n рун.
func (v *Validator) MinLen(field, value string, n int) {
	// TODO: реализуй
}

// MaxLen — не больше n рун.
func (v *Validator) MaxLen(field, value string, n int) {
	// TODO: реализуй
}

// Email — простая проверка формата email.
func (v *Validator) Email(field, value string) {
	// TODO: реализуй
}

// Range — lo <= n <= hi.
func (v *Validator) Range(field string, n, lo, hi int) {
	// TODO: реализуй
}

// OneOf — value входит в allowed.
func (v *Validator) OneOf(field, value string, allowed ...string) {
	// TODO: реализуй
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
	// TODO: реализуй
	return nil
}
