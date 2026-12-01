// Упражнение 1.4 — Глаголы %v, %+v, %#v, %T
//
// Пакет fmt умеет печатать любое значение. Разные глаголы показывают его по-разному.
// Тип any означает «значение любого типа» (подробно — в главе 9).
//
// 1. Describe(v any) string — вернуть "<тип>: <значение>":
//   - Describe(42)             == "int: 42"
//   - Describe([]int{1, 2, 3}) == "[]int: [1 2 3]"
//   - Describe(Point{1, -2})   == "describe.Point: {1 -2}"
//   - Describe(nil)            == "<nil>: <nil>"
//
// 2. GoSyntax(v any) string — значение в синтаксисе Go:
//   - GoSyntax("hi")           == `"hi"`
//   - GoSyntax([]int{1, 2})    == "[]int{1, 2}"
//   - GoSyntax(Point{3, 4})    == "describe.Point{X:3, Y:4}"
//
// 3. Fields(p Point) string — структура с именами полей:
//   - Fields(Point{1, 2})      == "{X:1 Y:2}"
//
// Проверка: go test ./exercises/ch01/ex04_describe
//
// Подсказка: %T — тип, %v — значение, %+v — с именами полей, %#v — синтаксис Go.
package describe

// Point — точка на плоскости.
type Point struct {
	X, Y int
}

// Describe возвращает "тип: значение".
func Describe(v any) string {
	// TODO: реализуй
	return ""
}

// GoSyntax возвращает значение в синтаксисе Go.
func GoSyntax(v any) string {
	// TODO: реализуй
	return ""
}

// Fields печатает структуру вместе с именами полей.
func Fields(p Point) string {
	// TODO: реализуй
	return ""
}
