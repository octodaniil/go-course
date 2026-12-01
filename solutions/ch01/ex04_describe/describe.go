// Упражнение 1.4 — Глаголы %v, %+v, %#v, %T
//
// Эталонное решение.
package describe

import "fmt"

// Point — точка на плоскости.
type Point struct {
	X, Y int
}

// Describe возвращает "тип: значение".
func Describe(v any) string {
	// Один и тот же аргумент можно использовать в формате дважды.
	// Ещё вариант: fmt.Sprintf("%[1]T: %[1]v", v) — явные индексы аргументов.
	return fmt.Sprintf("%T: %v", v, v)
}

// GoSyntax возвращает значение в синтаксисе Go (как его записали бы в коде).
func GoSyntax(v any) string {
	return fmt.Sprintf("%#v", v)
}

// Fields печатает структуру вместе с именами полей.
func Fields(p Point) string {
	return fmt.Sprintf("%+v", p)
}
