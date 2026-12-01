// Упражнение 8.1 — Геометрия (решение)
//
// Point, Rect и Circle — маленькие значения (16–32 байта), поэтому методы, которые
// только читают данные, объявлены с получателем-значением. Translate и Scale меняют
// прямоугольник — им нужен получатель-указатель, иначе они изменили бы копию.
package geometry

import "math"

// Point — точка на плоскости.
type Point struct {
	X, Y float64
}

// Rect — прямоугольник, параллельный осям.
type Rect struct {
	Min, Max Point
}

// Circle — круг.
type Circle struct {
	Center Point
	R      float64
}

// Distance возвращает расстояние от p до q.
func (p Point) Distance(q Point) float64 {
	// Hypot аккуратнее, чем Sqrt(dx*dx + dy*dy): не переполняется на больших числах.
	return math.Hypot(q.X-p.X, q.Y-p.Y)
}

// Add возвращает сумму точек как векторов. p — копия, поэтому её можно
// менять и вернуть: оригинал вызывающего не изменится.
func (p Point) Add(q Point) Point {
	p.X += q.X
	p.Y += q.Y
	return p
}

// Width возвращает ширину прямоугольника.
func (r Rect) Width() float64 { return r.Max.X - r.Min.X }

// Height возвращает высоту прямоугольника.
func (r Rect) Height() float64 { return r.Max.Y - r.Min.Y }

// Area возвращает площадь прямоугольника.
func (r Rect) Area() float64 { return r.Width() * r.Height() }

// Perimeter возвращает периметр прямоугольника.
func (r Rect) Perimeter() float64 { return 2 * (r.Width() + r.Height()) }

// Contains сообщает, лежит ли p внутри прямоугольника или на его границе.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.Min.X && p.X <= r.Max.X && p.Y >= r.Min.Y && p.Y <= r.Max.Y
}

// Translate сдвигает прямоугольник на вектор d.
func (r *Rect) Translate(d Point) {
	// r.Min — это (*r).Min: Go разыменовывает указатель автоматически.
	r.Min = r.Min.Add(d)
	r.Max = r.Max.Add(d)
}

// Scale растягивает прямоугольник в k раз относительно угла Min.
func (r *Rect) Scale(k float64) {
	r.Max = Point{
		X: r.Min.X + r.Width()*k,
		Y: r.Min.Y + r.Height()*k,
	}
}

// Area возвращает площадь круга.
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// Perimeter возвращает длину окружности.
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// Contains сообщает, лежит ли p внутри круга или на его границе.
func (c Circle) Contains(p Point) bool {
	return c.Center.Distance(p) <= c.R
}
