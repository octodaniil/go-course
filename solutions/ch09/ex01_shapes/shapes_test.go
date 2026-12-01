package shapes

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestAreaPerimeter(t *testing.T) {
	tests := []struct {
		name      string
		shape     Shape
		area, per float64
	}{
		{"прямоугольник 3x4", Rect{W: 3, H: 4}, 12, 14},
		{"квадрат 1x1", Rect{W: 1, H: 1}, 1, 4},
		{"круг r=1", Circle{R: 1}, math.Pi, 2 * math.Pi},
		{"круг r=0", Circle{R: 0}, 0, 0},
		{"треугольник 3-4-5", Triangle{A: 3, B: 4, C: 5}, 6, 12},
		{"указатель на прямоугольник", &Rect{W: 2, H: 5}, 10, 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.shape.Area(); !almostEqual(got, tt.area) {
				t.Errorf("%#v.Area() = %v, ожидалось %v", tt.shape, got, tt.area)
			}
			if got := tt.shape.Perimeter(); !almostEqual(got, tt.per) {
				t.Errorf("%#v.Perimeter() = %v, ожидалось %v", tt.shape, got, tt.per)
			}
		})
	}
}

func TestTotalArea(t *testing.T) {
	tests := []struct {
		name   string
		shapes []Shape
		want   float64
	}{
		{"пусто", nil, 0},
		{"одна фигура", []Shape{Rect{W: 2, H: 3}}, 6},
		{"смесь", []Shape{Rect{W: 2, H: 3}, Triangle{A: 3, B: 4, C: 5}, Circle{R: 1}}, 12 + math.Pi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TotalArea(tt.shapes); !almostEqual(got, tt.want) {
				t.Errorf("TotalArea(%v) = %v, ожидалось %v", tt.shapes, got, tt.want)
			}
		})
	}
}

func TestLargest(t *testing.T) {
	tests := []struct {
		name   string
		shapes []Shape
		want   Shape
		ok     bool
	}{
		{"пусто", nil, nil, false},
		{"одна", []Shape{Circle{R: 2}}, Circle{R: 2}, true},
		{"круг больше", []Shape{Rect{W: 1, H: 1}, Circle{R: 2}, Triangle{A: 3, B: 4, C: 5}}, Circle{R: 2}, true},
		{"при равенстве — первая", []Shape{Rect{W: 2, H: 3}, Rect{W: 3, H: 2}}, Rect{W: 2, H: 3}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Largest(tt.shapes)
			if ok != tt.ok || got != tt.want {
				t.Errorf("Largest(%v) = (%v, %v), ожидалось (%v, %v)", tt.shapes, got, ok, tt.want, tt.ok)
			}
		})
	}
}
