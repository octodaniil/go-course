// Упражнение 9.1 — Фигуры
//
// Опиши интерфейс фигуры и несколько её реализаций, а затем напиши функции,
// которые работают с любыми фигурами через интерфейс.
//
// Интерфейс Shape уже объявлен: Area() float64 и Perimeter() float64.
//
// Реализуй методы:
//   - Rect{W, H}       — площадь W*H, периметр 2*(W+H);
//   - Circle{R}        — площадь πR², периметр 2πR (используй math.Pi);
//   - Triangle{A,B,C}  — стороны треугольника; периметр A+B+C,
//     площадь по формуле Герона: p = периметр/2, S = √(p(p−A)(p−B)(p−C)).
//
// Функции:
//   - TotalArea(shapes) — сумма площадей (для пустого среза 0);
//   - Largest(shapes)   — фигура с наибольшей площадью и true; при равенстве
//     площадей возвращается та, что раньше в срезе; для пустого — (nil, false).
//
// Пример:
//
//	TotalArea([]Shape{Rect{2, 3}, Triangle{3, 4, 5}}) == 12
//
// Подсказка: делай методы с получателем-значением — тогда и Rect, и *Rect
// будут удовлетворять Shape (тесты проверяют оба варианта).
// Подсказка: добавь строку var _ Shape = Rect{} — компилятор проверит реализацию.
package shapes

// Shape — любая плоская фигура.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rect — прямоугольник со сторонами W и H.
type Rect struct{ W, H float64 }

// Circle — круг радиуса R.
type Circle struct{ R float64 }

// Triangle — треугольник по трём сторонам.
type Triangle struct{ A, B, C float64 }

func (r Rect) Area() float64 {
	// TODO: реализуй
	return 0
}

func (r Rect) Perimeter() float64 {
	// TODO: реализуй
	return 0
}

func (c Circle) Area() float64 {
	// TODO: реализуй
	return 0
}

func (c Circle) Perimeter() float64 {
	// TODO: реализуй
	return 0
}

func (t Triangle) Area() float64 {
	// TODO: реализуй (формула Герона)
	return 0
}

func (t Triangle) Perimeter() float64 {
	// TODO: реализуй
	return 0
}

// TotalArea возвращает сумму площадей всех фигур.
func TotalArea(shapes []Shape) float64 {
	// TODO: реализуй
	return 0
}

// Largest возвращает фигуру с наибольшей площадью.
func Largest(shapes []Shape) (Shape, bool) {
	// TODO: реализуй
	return nil, false
}
