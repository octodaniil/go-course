package geometry

import (
	"math"
	"testing"
)

const eps = 1e-9

func near(a, b float64) bool { return math.Abs(a-b) < eps }

func TestPoint(t *testing.T) {
	tests := []struct {
		p, q Point
		dist float64
		sum  Point
	}{
		{Point{0, 0}, Point{3, 4}, 5, Point{3, 4}},
		{Point{1, 1}, Point{1, 1}, 0, Point{2, 2}},
		{Point{-1, -2}, Point{2, 2}, 5, Point{1, 0}},
	}
	for _, tt := range tests {
		if got := tt.p.Distance(tt.q); !near(got, tt.dist) {
			t.Errorf("%+v.Distance(%+v) = %v, ожидалось %v", tt.p, tt.q, got, tt.dist)
		}
		p := tt.p
		if got := p.Add(tt.q); got != tt.sum {
			t.Errorf("%+v.Add(%+v) = %+v, ожидалось %+v", tt.p, tt.q, got, tt.sum)
		}
		if p != tt.p {
			t.Errorf("Add не должен менять получатель: был %+v, стал %+v", tt.p, p)
		}
	}
}

func TestRectMeasures(t *testing.T) {
	tests := []struct {
		r                 Rect
		w, h, area, perim float64
	}{
		{Rect{Point{0, 0}, Point{4, 3}}, 4, 3, 12, 14},
		{Rect{Point{-1, -1}, Point{1, 1}}, 2, 2, 4, 8},
		{Rect{Point{2, 2}, Point{2, 5}}, 0, 3, 0, 6},
	}
	for _, tt := range tests {
		if got := tt.r.Width(); !near(got, tt.w) {
			t.Errorf("%+v.Width() = %v, ожидалось %v", tt.r, got, tt.w)
		}
		if got := tt.r.Height(); !near(got, tt.h) {
			t.Errorf("%+v.Height() = %v, ожидалось %v", tt.r, got, tt.h)
		}
		if got := tt.r.Area(); !near(got, tt.area) {
			t.Errorf("%+v.Area() = %v, ожидалось %v", tt.r, got, tt.area)
		}
		if got := tt.r.Perimeter(); !near(got, tt.perim) {
			t.Errorf("%+v.Perimeter() = %v, ожидалось %v", tt.r, got, tt.perim)
		}
	}
}

func TestRectContains(t *testing.T) {
	r := Rect{Point{0, 0}, Point{4, 3}}
	tests := []struct {
		p    Point
		want bool
	}{
		{Point{1, 1}, true},
		{Point{0, 0}, true},
		{Point{4, 3}, true},
		{Point{4, 1.5}, true},
		{Point{5, 1}, false},
		{Point{-0.1, 1}, false},
		{Point{2, 3.01}, false},
	}
	for _, tt := range tests {
		if got := r.Contains(tt.p); got != tt.want {
			t.Errorf("%+v.Contains(%+v) = %v, ожидалось %v", r, tt.p, got, tt.want)
		}
	}
}

func TestRectMutations(t *testing.T) {
	r := Rect{Point{0, 0}, Point{4, 3}}
	r.Translate(Point{1, 1})
	if want := (Rect{Point{1, 1}, Point{5, 4}}); r != want {
		t.Fatalf("после Translate({1 1}) прямоугольник = %+v, ожидалось %+v", r, want)
	}
	r.Scale(2)
	if want := (Rect{Point{1, 1}, Point{9, 7}}); r != want {
		t.Errorf("после Scale(2) прямоугольник = %+v, ожидалось %+v", r, want)
	}

	// Метод с указателем-получателем через указатель и через элемент среза.
	rects := []Rect{{Point{0, 0}, Point{1, 1}}}
	rects[0].Translate(Point{10, 0})
	if want := (Rect{Point{10, 0}, Point{11, 1}}); rects[0] != want {
		t.Errorf("rects[0].Translate должен изменить элемент среза: %+v, ожидалось %+v", rects[0], want)
	}
	p := &Rect{Point{0, 0}, Point{2, 2}}
	p.Scale(0.5)
	if want := (Rect{Point{0, 0}, Point{1, 1}}); *p != want {
		t.Errorf("после Scale(0.5) = %+v, ожидалось %+v", *p, want)
	}
}

func TestCircle(t *testing.T) {
	c := Circle{Center: Point{1, 1}, R: 2}
	if got, want := c.Area(), 4*math.Pi; !near(got, want) {
		t.Errorf("%+v.Area() = %v, ожидалось %v", c, got, want)
	}
	if got, want := c.Perimeter(), 4*math.Pi; !near(got, want) {
		t.Errorf("%+v.Perimeter() = %v, ожидалось %v", c, got, want)
	}
	tests := []struct {
		p    Point
		want bool
	}{
		{Point{1, 1}, true},
		{Point{3, 1}, true},
		{Point{2, 2}, true},
		{Point{3, 3}, false},
		{Point{-1.01, 1}, false},
	}
	for _, tt := range tests {
		if got := c.Contains(tt.p); got != tt.want {
			t.Errorf("%+v.Contains(%+v) = %v, ожидалось %v", c, tt.p, got, tt.want)
		}
	}
}
