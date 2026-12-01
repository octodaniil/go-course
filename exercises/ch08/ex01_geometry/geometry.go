// Упражнение 8.1 — Геометрия
//
// Типы Point, Rect и Circle уже объявлены. Реализуй их методы.
//
// Point:
//   - Distance(q Point) float64 — расстояние между точками (math.Hypot);
//   - Add(q Point) Point — покоординатная сумма (НЕ меняет p, возвращает новую точку).
//
// Rect — прямоугольник со сторонами, параллельными осям; Min — левый нижний угол,
// Max — правый верхний (можно считать, что Min.X <= Max.X и Min.Y <= Max.Y):
//   - Width(), Height(), Area(), Perimeter() float64;
//   - Contains(p Point) bool — лежит ли точка внутри или на границе;
//   - Translate(d Point) — СДВИГАЕТ сам прямоугольник на вектор d (меняет получатель!);
//   - Scale(k float64) — растягивает прямоугольник в k раз относительно угла Min (меняет
//     получатель: Min остаётся на месте, ширина и высота умножаются на k).
//
// Circle — круг с центром Center и радиусом R:
//   - Area(), Perimeter() float64 (π — math.Pi);
//   - Contains(p Point) bool.
//
// Подумай, какой получатель нужен каждому методу. Методы, которые меняют объект, — с
// получателем-указателем, остальные — со значением (это маленькие значения-«числа»).
// Сигнатуры ниже уже выбраны правильно — посмотри на них и объясни себе почему.
//
// Пример:
//
//	r := Rect{Min: Point{0, 0}, Max: Point{4, 3}}
//	r.Area()               // 12
//	r.Translate(Point{1, 1})
//	r                      // {Min:{1 1} Max:{5 4}}
package geometry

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
	// TODO: реализуй
	return 0
}

// Add возвращает сумму точек как векторов.
func (p Point) Add(q Point) Point {
	// TODO: реализуй
	return Point{}
}

// Width возвращает ширину прямоугольника.
func (r Rect) Width() float64 {
	// TODO: реализуй
	return 0
}

// Height возвращает высоту прямоугольника.
func (r Rect) Height() float64 {
	// TODO: реализуй
	return 0
}

// Area возвращает площадь прямоугольника.
func (r Rect) Area() float64 {
	// TODO: реализуй
	return 0
}

// Perimeter возвращает периметр прямоугольника.
func (r Rect) Perimeter() float64 {
	// TODO: реализуй
	return 0
}

// Contains сообщает, лежит ли p внутри прямоугольника или на его границе.
func (r Rect) Contains(p Point) bool {
	// TODO: реализуй
	return false
}

// Translate сдвигает прямоугольник на вектор d.
func (r *Rect) Translate(d Point) {
	// TODO: реализуй
}

// Scale растягивает прямоугольник в k раз относительно угла Min.
func (r *Rect) Scale(k float64) {
	// TODO: реализуй
}

// Area возвращает площадь круга.
func (c Circle) Area() float64 {
	// TODO: реализуй
	return 0
}

// Perimeter возвращает длину окружности.
func (c Circle) Perimeter() float64 {
	// TODO: реализуй
	return 0
}

// Contains сообщает, лежит ли p внутри круга или на его границе.
func (c Circle) Contains(p Point) bool {
	// TODO: реализуй
	return false
}
