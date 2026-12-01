// Упражнение 9.2 — Stringer
//
// Пакет fmt, печатая значение, проверяет, реализует ли оно интерфейс
// fmt.Stringer (метод String() string). Если да — печатается результат String().
// Реализуй String() для четырёх типов:
//
//	IPAddr{127, 0, 0, 1}        -> "127.0.0.1"
//	Celsius(21.5)               -> "21.5°C"   (всегда один знак после точки)
//	Point{1, 2}                 -> "(1, 2)"
//	Path{{0, 0}, {1, 2}}        -> "(0, 0) -> (1, 2)"
//	Path{} и Path(nil)          -> "<empty>"
//
// Тесты печатают и значения, и указатели (&Point{...}), и срезы таких значений.
//
// Подсказка: внутри Celsius.String() не используй %v с самим c — это снова
// вызовет String() и уйдёт в бесконечную рекурсию. Приведи к float64.
// Подсказка: получатель-значение (func (p Point) String()) делает метод
// доступным и для Point, и для *Point.
// Подсказка: strings.Join пригодится для Path.
package stringer

// IPAddr — IPv4-адрес.
type IPAddr [4]byte

func (ip IPAddr) String() string {
	// TODO: реализуй
	return ""
}

// Celsius — температура в градусах Цельсия.
type Celsius float64

func (c Celsius) String() string {
	// TODO: реализуй
	return ""
}

// Point — точка на плоскости.
type Point struct{ X, Y int }

func (p Point) String() string {
	// TODO: реализуй
	return ""
}

// Path — ломаная из точек.
type Path []Point

func (p Path) String() string {
	// TODO: реализуй
	return ""
}
