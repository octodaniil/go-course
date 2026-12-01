// Упражнение 11.1 — Экспорт и инкапсуляция (эталонное решение)
package counter

import (
	"errors"
	"fmt"
)

// Экспортируемые ошибки — часть API: пользователь пакета может сравнить
// с ними через errors.Is.
var (
	ErrEmptyName = errors.New("counter: empty name")
	ErrBadStep   = errors.New("counter: step must be positive")
)

// Counter — счётчик с шагом. Все поля неэкспортируемые: снаружи пакета
// их нельзя ни прочитать, ни испортить, поэтому инварианты (name не пуст,
// step > 0) гарантирует конструктор, и только он.
type Counter struct {
	name  string
	value int
	step  int
}

// New — конструктор: единственный способ получить корректный Counter.
// Возвращаем *Counter, потому что методы меняют состояние.
func New(name string, step int) (*Counter, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	if step <= 0 {
		return nil, fmt.Errorf("%w: got %d", ErrBadStep, step)
	}
	return &Counter{name: name, step: step}, nil
}

// MustNew — как New, но паникует при ошибке. По соглашению Must-функции
// используют при инициализации пакетных переменных, где ошибка — баг.
func MustNew(name string, step int) *Counter {
	c, err := New(name, step)
	if err != nil {
		panic(err)
	}
	return c
}

// Inc увеличивает счётчик на шаг и возвращает новое значение.
func (c *Counter) Inc() int {
	c.value += c.step
	return c.value
}

// Value — геттер. По соглашению Go геттеры называют без префикса Get:
// Value(), а не GetValue().
func (c *Counter) Value() int { return c.value }

// Name возвращает имя счётчика.
func (c *Counter) Name() string { return c.name }

// Reset обнуляет значение.
func (c *Counter) Reset() { c.value = 0 }

// String делает Counter удобным для печати.
func (c *Counter) String() string { return fmt.Sprintf("%s=%d", c.name, c.value) }

// Пакетный счётчик по умолчанию — неэкспортируемая переменная, доступ
// только через функции. Так устроены, например, log.Printf и http.Handle.
var std = MustNew("default", 1)

// Inc увеличивает счётчик по умолчанию.
func Inc() int { return std.Inc() }

// Value возвращает значение счётчика по умолчанию.
func Value() int { return std.Value() }
