// Упражнение 9.8 — Композиция интерфейсов
//
// Маленькие интерфейсы хороши тем, что их можно собирать в большие прямо на
// месте, а большие — «ужимать» до маленьких. Реализуй:
//
//   - NewReadCloser(r, c) — возвращает io.ReadCloser, который читает из r, а
//     при Close вызывает c.Close() и возвращает его ошибку. Если c == nil,
//     Close просто возвращает nil. Подсказка: анонимная структура со
//     встроенными io.Reader и io.Closer — struct{ io.Reader; io.Closer }.
//     Для случая c == nil вспомни io.NopCloser.
//
//   - CloseAll(cs...) — закрывает все Closer-ы в ОБРАТНОМ порядке (как
//     сработали бы defer-ы), пропуская nil. Закрывает все, даже если какой-то
//     вернул ошибку, и возвращает ПЕРВУЮ ошибку в порядке закрытия (или nil).
//     Пример: CloseAll(c1, c2, c3) закрывает c3, c2, c1; если c3 и c2 вернули
//     ошибки — результат — ошибка c3.
//
//   - OnlyWriter(w) — возвращает io.Writer, у которого есть ТОЛЬКО метод Write
//     (никаких ReadFrom, WriteString и т.д.), делегирующий в w. Так поступают,
//     когда нужно спрятать «необязательные» методы (например, чтобы io.Copy не
//     пошёл по быстрому пути). Подсказка: структура с одним встроенным
//     io.Writer — её набор методов ровно {Write}.
//
//   - greeterFake — тестовая заглушка для БОЛЬШОГО интерфейса Greeter. Сделай
//     так, чтобы greeterFake реализовал Greeter, написав явно только метод
//     Name. Подсказка: встрой Greeter в структуру (раздел 9.7, «Частичная
//     реализация»). Функция Greet вызывает только Name.
//
// Пример:
//
//	rc := NewReadCloser(gzipReader, file) // Read — из gzip, Close — у файла
//	defer rc.Close()
package compose

import "io"

// NewReadCloser собирает io.ReadCloser из Reader и Closer.
func NewReadCloser(r io.Reader, c io.Closer) io.ReadCloser {
	// TODO: реализуй
	return nil
}

// CloseAll закрывает cs в обратном порядке и возвращает первую ошибку.
func CloseAll(cs ...io.Closer) error {
	// TODO: реализуй
	return nil
}

// OnlyWriter прячет все методы w, кроме Write.
func OnlyWriter(w io.Writer) io.Writer {
	// TODO: реализуй
	return nil
}

// Greeter — «большой» интерфейс, как в чужой библиотеке.
type Greeter interface {
	Name() string
	Language() string
	Formal() bool
	Signature() string
}

// Greet использует только метод Name.
func Greet(g Greeter) string {
	return "Привет, " + g.Name() + "!"
}

// greeterFake — заглушка для тестов: явно реализует только Name.
// TODO: добавь встраивание, чтобы greeterFake реализовал весь Greeter.
type greeterFake struct {
	name string
}

// Name возвращает имя.
func (g greeterFake) Name() string {
	// TODO: реализуй
	return ""
}
