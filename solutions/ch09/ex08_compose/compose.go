// Упражнение 9.8 — Композиция интерфейсов (решение)
package compose

import "io"

// NewReadCloser собирает io.ReadCloser из Reader и Closer.
//
// Анонимная структура со встроенными интерфейсами — самый короткий способ
// «склеить» поведение: Read продвигается из r, Close — из c. Новый
// именованный тип не нужен.
func NewReadCloser(r io.Reader, c io.Closer) io.ReadCloser {
	if c == nil {
		// Встроенный nil-Closer запаниковал бы при Close, поэтому для
		// «нечего закрывать» используем готовый адаптер из io.
		return io.NopCloser(r)
	}
	return struct {
		io.Reader
		io.Closer
	}{r, c}
}

// CloseAll закрывает cs в обратном порядке и возвращает первую ошибку.
//
// Обратный порядок повторяет семантику defer: ресурс, открытый последним
// (и, возможно, зависящий от предыдущих), закрывается первым.
func CloseAll(cs ...io.Closer) error {
	var first error
	for i := len(cs) - 1; i >= 0; i-- {
		if cs[i] == nil {
			continue
		}
		// Закрываем ВСЕ ресурсы, даже после ошибки, — иначе утечка.
		if err := cs[i].Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// onlyWriter — структура с единственным встроенным io.Writer. Её набор
// методов — ровно {Write}: все прочие методы исходного значения (ReadFrom,
// WriteString, ...) не продвигаются, потому что их нет в интерфейсе io.Writer.
type onlyWriter struct {
	io.Writer
}

// OnlyWriter прячет все методы w, кроме Write.
func OnlyWriter(w io.Writer) io.Writer {
	return onlyWriter{w}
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
//
// Встроенный (nil) Greeter «дарит» структуре остальные методы интерфейса.
// Если код неожиданно вызовет, например, Language, будет паника с понятным
// стеком — это лучше, чем молча работающая пустая реализация.
type greeterFake struct {
	Greeter
	name string
}

// Name возвращает имя.
func (g greeterFake) Name() string {
	return g.name
}
