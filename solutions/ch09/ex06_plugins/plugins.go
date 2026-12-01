// Упражнение 9.6 — Плагины и стратегия (эталонное решение)
package plugins

import (
	"fmt"
	"strings"
)

// Transformer — «плагин», преобразующий строку. Pipeline и Registry зависят
// только от этого интерфейса и ничего не знают о конкретных реализациях.
type Transformer interface {
	Name() string
	Transform(s string) string
}

// Проверки реализации на этапе компиляции.
var (
	_ Transformer = Upper{}
	_ Transformer = Reverse{}
	_ Transformer = Replace{}
	_ Transformer = Func{}
)

// Upper переводит строку в верхний регистр.
type Upper struct{}

func (Upper) Name() string              { return "upper" }
func (Upper) Transform(s string) string { return strings.ToUpper(s) }

// Reverse переворачивает строку по рунам (а не по байтам — иначе кириллица
// превратится в мусор).
type Reverse struct{}

func (Reverse) Name() string { return "reverse" }
func (Reverse) Transform(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Replace заменяет все вхождения Old на New.
type Replace struct{ Old, New string }

func (Replace) Name() string                { return "replace" }
func (r Replace) Transform(s string) string { return strings.ReplaceAll(s, r.Old, r.New) }

// Func — адаптер: превращает обычную функцию в Transformer. Тот же приём,
// что http.HandlerFunc в стандартной библиотеке.
type Func struct {
	N string
	F func(string) string
}

func (f Func) Name() string              { return f.N }
func (f Func) Transform(s string) string { return f.F(s) }

// Pipeline применяет преобразования по порядку.
type Pipeline struct {
	steps []Transformer
}

// Use добавляет шаги и возвращает сам конвейер, чтобы вызовы можно было
// сцеплять: p.Use(a).Use(b).
func (p *Pipeline) Use(ts ...Transformer) *Pipeline {
	p.steps = append(p.steps, ts...)
	return p
}

// Run прогоняет строку через все шаги. Нулевое значение Pipeline готово
// к работе и просто возвращает строку без изменений.
func (p *Pipeline) Run(s string) string {
	for _, t := range p.steps {
		s = t.Transform(s)
	}
	return s
}

// Names возвращает имена шагов по порядку.
func (p *Pipeline) Names() []string {
	names := make([]string, 0, len(p.steps))
	for _, t := range p.steps {
		names = append(names, t.Name())
	}
	return names
}

// Registry хранит плагины по имени.
type Registry struct {
	plugins map[string]Transformer
}

// NewRegistry создаёт пустой реестр. Конструктор нужен, потому что
// нулевое значение map — nil, и запись в него вызовет панику.
func NewRegistry() *Registry {
	return &Registry{plugins: make(map[string]Transformer)}
}

// Register добавляет плагин. Повторное имя — ошибка.
func (r *Registry) Register(t Transformer) error {
	name := t.Name()
	if name == "" {
		return fmt.Errorf("plugin has empty name")
	}
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %q already registered", name)
	}
	r.plugins[name] = t
	return nil
}

// Build собирает конвейер из плагинов по именам.
func (r *Registry) Build(names ...string) (*Pipeline, error) {
	p := &Pipeline{}
	for _, name := range names {
		t, ok := r.plugins[name]
		if !ok {
			return nil, fmt.Errorf("unknown plugin %q", name)
		}
		p.Use(t)
	}
	return p, nil
}
