// Упражнение 11.4 — Реестр и init() (эталонное решение)
package registry

import (
	"encoding/base64"
	"sort"
	"strings"
	"sync"
)

// Codec кодирует строку.
type Codec interface {
	Name() string
	Encode(s string) string
}

// Registry — потокобезопасный реестр кодеков. Так устроены database/sql
// (драйверы), image (форматы), encoding (кодировки): пакеты-плагины
// регистрируют себя, а основной код ищет их по имени.
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec
}

// NewRegistry создаёт пустой реестр.
func NewRegistry() *Registry {
	return &Registry{codecs: make(map[string]Codec)}
}

// Register добавляет кодек и паникует при ошибке программиста: nil, пустое
// имя или повторная регистрация. Так же поступает sql.Register — регистрация
// происходит в init(), и обнаружить конфликт лучше сразу при старте.
func (r *Registry) Register(c Codec) {
	if c == nil {
		panic("registry: Register codec is nil")
	}
	name := c.Name()
	if name == "" {
		panic("registry: Register codec with empty name")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.codecs[name]; dup {
		panic("registry: Register called twice for codec " + name)
	}
	r.codecs[name] = c
}

// Lookup ищет кодек по имени. Читателей может быть много одновременно —
// поэтому RLock.
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.codecs[name]
	return c, ok
}

// Names возвращает отсортированные имена: порядок обхода map случаен,
// а API должен быть детерминированным.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.codecs))
	for name := range r.codecs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Default — реестр пакета. Инициализация пакетных переменных происходит
// ДО вызова init(), поэтому в init() Default уже готов.
var Default = NewRegistry()

// Register регистрирует кодек в Default.
func Register(c Codec) { Default.Register(c) }

// Lookup ищет кодек в Default.
func Lookup(name string) (Codec, bool) { return Default.Lookup(name) }

// Встроенные кодеки (неэкспортируемые типы: пользователю они доступны
// только через реестр и интерфейс Codec).
type upper struct{}

func (upper) Name() string           { return "upper" }
func (upper) Encode(s string) string { return strings.ToUpper(s) }

type reverse struct{}

func (reverse) Name() string { return "reverse" }
func (reverse) Encode(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

type b64 struct{}

func (b64) Name() string           { return "base64" }
func (b64) Encode(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// init регистрирует встроенные кодеки при загрузке пакета.
func init() {
	Register(upper{})
	Register(reverse{})
	Register(b64{})
}

// EncodeWith последовательно применяет кодеки из Default.
func EncodeWith(s string, names ...string) (string, bool) {
	for _, name := range names {
		c, ok := Lookup(name)
		if !ok {
			return "", false
		}
		s = c.Encode(s)
	}
	return s, true
}
