// Упражнение 9.1 — Фигуры (эталонное решение)
package shapes

import "math"

// Shape — любая плоская фигура. Интерфейс маленький: только то, что нужно
// потребителям (TotalArea, Largest).
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Проверки на этапе компиляции: если какой-то тип перестанет реализовывать
// Shape (например, опечатка в имени метода), сборка сломается здесь, а не в
// неожиданном месте у пользователя пакета.
var (
	_ Shape = Rect{}
	_ Shape = Circle{}
	_ Shape = Triangle{}
)

// Rect — прямоугольник со сторонами W и H.
type Rect struct{ W, H float64 }

// Circle — круг радиуса R.
type Circle struct{ R float64 }

// Triangle — треугольник по трём сторонам.
type Triangle struct{ A, B, C float64 }

// Методы с получателем-значением: фигуры маленькие и неизменяемые,
// поэтому и Rect, и *Rect реализуют Shape.

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// Area считает площадь по формуле Герона.
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}

func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }

// TotalArea работает с любыми фигурами — в том числе с теми, которых ещё не
// существует. Это и есть полиморфизм через интерфейсы.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

// Largest возвращает фигуру с наибольшей площадью. При равенстве побеждает
// первая. Для пустого среза — (nil, false).
func Largest(shapes []Shape) (Shape, bool) {
	if len(shapes) == 0 {
		return nil, false
	}
	best := shapes[0]
	for _, s := range shapes[1:] {
		if s.Area() > best.Area() { // строго больше — сохраняем первую при равенстве
			best = s
		}
	}
	return best, true
}
