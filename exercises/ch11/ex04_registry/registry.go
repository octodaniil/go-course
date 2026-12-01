// Упражнение 11.4 — Реестр и init()
//
// Паттерн «реестр»: пакеты регистрируют свои реализации, а основной код
// находит их по имени. Так работают database/sql (драйверы) и image
// (форматы): import _ "github.com/lib/pq" вызывает init() драйвера, который
// вызывает sql.Register.
//
// Registry (потокобезопасный):
//   - NewRegistry() *Registry;
//   - Register(c Codec) — ПАНИКУЕТ, если c == nil (сообщение содержит "nil"),
//     если c.Name() пустое (сообщение содержит "empty name") или если имя уже
//     занято (сообщение содержит это имя);
//   - Lookup(name) (Codec, bool);
//   - Names() []string — отсортированные имена.
//
// Пакетный уровень:
//   - var Default — реестр по умолчанию; функции Register и Lookup работают с ним;
//   - в init() зарегистрируй три встроенных кодека: upper (strings.ToUpper),
//     reverse (переворот по рунам) и base64 (base64.StdEncoding);
//   - EncodeWith(s, names...) — применяет кодеки из Default по порядку;
//     если какого-то нет — ("", false).
//
// Подсказка: sync.RWMutex — Lock для записи, RLock для чтения.
// Подсказка: пакетные переменные инициализируются ДО init(), поэтому в init()
// Default уже можно использовать.
package registry

import "sync"

// Codec кодирует строку.
type Codec interface {
	Name() string
	Encode(s string) string
}

// Registry — потокобезопасный реестр кодеков.
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec
}

// NewRegistry создаёт пустой реестр.
func NewRegistry() *Registry {
	// TODO: реализуй
	return &Registry{}
}

// Register добавляет кодек или паникует.
func (r *Registry) Register(c Codec) {
	// TODO: реализуй
}

// Lookup ищет кодек по имени.
func (r *Registry) Lookup(name string) (Codec, bool) {
	// TODO: реализуй
	return nil, false
}

// Names возвращает отсортированные имена.
func (r *Registry) Names() []string {
	// TODO: реализуй
	return nil
}

// Default — реестр пакета.
var Default = NewRegistry()

// Register регистрирует кодек в Default.
func Register(c Codec) {
	// TODO: реализуй
}

// Lookup ищет кодек в Default.
func Lookup(name string) (Codec, bool) {
	// TODO: реализуй
	return nil, false
}

type upper struct{}

func (upper) Name() string {
	// TODO: реализуй
	return ""
}

func (upper) Encode(s string) string {
	// TODO: реализуй
	return ""
}

type reverse struct{}

func (reverse) Name() string {
	// TODO: реализуй
	return ""
}

func (reverse) Encode(s string) string {
	// TODO: реализуй
	return ""
}

type b64 struct{}

func (b64) Name() string {
	// TODO: реализуй
	return ""
}

func (b64) Encode(s string) string {
	// TODO: реализуй
	return ""
}

func init() {
	// TODO: зарегистрируй встроенные кодеки upper{}, reverse{}, b64{}
}

// EncodeWith последовательно применяет кодеки из Default.
func EncodeWith(s string, names ...string) (string, bool) {
	// TODO: реализуй
	return "", false
}
