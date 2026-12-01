// Упражнение 9.6 — Плагины и стратегия
//
// Построй маленькую систему плагинов для обработки текста.
// Интерфейс Transformer: Name() string и Transform(s string) string.
//
// Реализации:
//   - Upper{}                — strings.ToUpper, имя "upper";
//   - Reverse{}              — переворот строки ПО РУНАМ, имя "reverse"
//     ("привет" -> "тевирп");
//   - Replace{Old, New}      — заменить все вхождения, имя "replace";
//   - Func{N, F}             — адаптер для обычной функции: имя N, Transform
//     вызывает F (как http.HandlerFunc).
//
// Pipeline — конвейер шагов:
//   - Use(ts ...Transformer) *Pipeline — добавляет шаги и возвращает тот же
//     указатель (чтобы писать p.Use(a).Use(b));
//   - Run(s) — применяет шаги по порядку; нулевой Pipeline возвращает s как есть;
//   - Names() — имена шагов по порядку.
//
// Registry — реестр плагинов по имени:
//   - NewRegistry() *Registry;
//   - Register(t) error — ошибка, если имя пустое или уже занято;
//   - Build(names...) (*Pipeline, error) — собрать конвейер; если какого-то
//     имени нет — ошибка, в тексте которой есть это имя.
//
// Подсказка: Pipeline и Registry не должны знать о конкретных типах —
// только об интерфейсе Transformer. Это паттерн «Стратегия».
package plugins

// Transformer — плагин, преобразующий строку.
type Transformer interface {
	Name() string
	Transform(s string) string
}

// Upper переводит строку в верхний регистр.
type Upper struct{}

func (Upper) Name() string {
	// TODO: реализуй
	return ""
}

func (Upper) Transform(s string) string {
	// TODO: реализуй
	return ""
}

// Reverse переворачивает строку по рунам.
type Reverse struct{}

func (Reverse) Name() string {
	// TODO: реализуй
	return ""
}

func (Reverse) Transform(s string) string {
	// TODO: реализуй
	return ""
}

// Replace заменяет все вхождения Old на New.
type Replace struct{ Old, New string }

func (Replace) Name() string {
	// TODO: реализуй
	return ""
}

func (r Replace) Transform(s string) string {
	// TODO: реализуй
	return ""
}

// Func — адаптер: превращает функцию в Transformer.
type Func struct {
	N string
	F func(string) string
}

func (f Func) Name() string {
	// TODO: реализуй
	return ""
}

func (f Func) Transform(s string) string {
	// TODO: реализуй
	return ""
}

// Pipeline применяет преобразования по порядку.
type Pipeline struct {
	steps []Transformer
}

// Use добавляет шаги в конвейер.
func (p *Pipeline) Use(ts ...Transformer) *Pipeline {
	// TODO: реализуй
	return nil
}

// Run прогоняет строку через все шаги.
func (p *Pipeline) Run(s string) string {
	// TODO: реализуй
	return ""
}

// Names возвращает имена шагов.
func (p *Pipeline) Names() []string {
	// TODO: реализуй
	return nil
}

// Registry хранит плагины по имени.
type Registry struct {
	plugins map[string]Transformer
}

// NewRegistry создаёт пустой реестр.
func NewRegistry() *Registry {
	// TODO: реализуй
	return &Registry{}
}

// Register добавляет плагин.
func (r *Registry) Register(t Transformer) error {
	// TODO: реализуй
	return nil
}

// Build собирает конвейер из плагинов по именам.
func (r *Registry) Build(names ...string) (*Pipeline, error) {
	// TODO: реализуй
	return nil, nil
}
