// Упражнение 11.1 — Экспорт и инкапсуляция
//
// Спроектируй маленький пакет так, чтобы его нельзя было использовать
// неправильно. Поля Counter неэкспортируемые (с маленькой буквы), значит,
// снаружи пакета корректный счётчик можно получить только через конструктор.
//
// New(name, step) (*Counter, error):
//   - name == "" -> (nil, ErrEmptyName);
//   - step <= 0  -> (nil, ошибка с текстом "counter: step must be positive: got <step>"),
//     для которой errors.Is(err, ErrBadStep) == true;
//   - иначе — счётчик со значением 0.
//
// MustNew(name, step) — как New, но при ошибке паникует ЭТОЙ ЖЕ ошибкой
// (panic(err)).
//
// Методы *Counter: Inc() int (прибавляет step, возвращает новое значение),
// Value() int, Name() string, Reset(), String() string ("<name>=<value>").
//
// Пакетные функции Inc() и Value() работают со счётчиком по умолчанию std
// (имя "default", шаг 1) — как log.Printf работает со стандартным логгером.
//
// Подсказка: fmt.Errorf("%w: got %d", ErrBadStep, step).
// Подсказка: в Go геттер называют Value(), а не GetValue().
package counter

import "errors"

// Ошибки пакета.
var (
	ErrEmptyName = errors.New("counter: empty name")
	ErrBadStep   = errors.New("counter: step must be positive")
)

// Counter — счётчик с шагом.
type Counter struct {
	name  string
	value int
	step  int
}

// New создаёт счётчик.
func New(name string, step int) (*Counter, error) {
	// TODO: реализуй
	return nil, nil
}

// MustNew создаёт счётчик или паникует.
func MustNew(name string, step int) *Counter {
	// TODO: реализуй
	return nil
}

// Inc увеличивает счётчик на шаг и возвращает новое значение.
func (c *Counter) Inc() int {
	// TODO: реализуй
	return 0
}

// Value возвращает текущее значение.
func (c *Counter) Value() int {
	// TODO: реализуй
	return 0
}

// Name возвращает имя счётчика.
func (c *Counter) Name() string {
	// TODO: реализуй
	return ""
}

// Reset обнуляет значение.
func (c *Counter) Reset() {
	// TODO: реализуй
}

// String возвращает "<name>=<value>".
func (c *Counter) String() string {
	// TODO: реализуй
	return ""
}

// Счётчик по умолчанию.
var std = MustNew("default", 1)

// Inc увеличивает счётчик по умолчанию.
func Inc() int {
	// TODO: реализуй
	return 0
}

// Value возвращает значение счётчика по умолчанию.
func Value() int {
	// TODO: реализуй
	return 0
}
