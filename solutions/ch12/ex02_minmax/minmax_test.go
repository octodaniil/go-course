package minmax

import (
	"testing"
	"time"
)

type Celsius float64

type Product struct {
	Name  string
	Price int
}

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum([]int) = %d, ожидалось 6", got)
	}
	if got := Sum([]float64{0.5, 0.25}); got != 0.75 {
		t.Errorf("Sum([]float64) = %v, ожидалось 0.75", got)
	}
	if got := Sum([]uint8{200, 50}); got != 250 {
		t.Errorf("Sum([]uint8) = %d, ожидалось 250", got)
	}
	// Именованный тип работает благодаря ~ в ограничении, результат — Celsius.
	var c Celsius = Sum([]Celsius{20.5, 1.5})
	if c != 22 {
		t.Errorf("Sum([]Celsius) = %v, ожидалось 22", c)
	}
	// time.Duration — это int64 по базовому типу.
	if got := Sum([]time.Duration{time.Second, 500 * time.Millisecond}); got != 1500*time.Millisecond {
		t.Errorf("Sum([]time.Duration) = %v, ожидалось 1.5s", got)
	}
	if got := Sum[int](nil); got != 0 {
		t.Errorf("Sum(nil) = %d, ожидалось 0", got)
	}
}

func TestAverage(t *testing.T) {
	if got, ok := Average([]int{1, 2, 3, 4}); got != 2.5 || !ok {
		t.Errorf("Average([1 2 3 4]) = (%v, %v), ожидалось (2.5, true)", got, ok)
	}
	if got, ok := Average([]Celsius{10, 20}); got != 15 || !ok {
		t.Errorf("Average([]Celsius) = (%v, %v), ожидалось (15, true)", got, ok)
	}
	if got, ok := Average([]float32{}); got != 0 || ok {
		t.Errorf("Average(пусто) = (%v, %v), ожидалось (0, false)", got, ok)
	}
}

func TestMax(t *testing.T) {
	if got, ok := Max([]int{3, -1, 7, 7, 2}); got != 7 || !ok {
		t.Errorf("Max(int) = (%v, %v), ожидалось (7, true)", got, ok)
	}
	if got, ok := Max([]int{-5, -3, -9}); got != -3 || !ok {
		t.Errorf("Max(отрицательные) = (%v, %v), ожидалось (-3, true)", got, ok)
	}
	if got, ok := Max([]string{"pear", "apple", "zebra", "mango"}); got != "zebra" || !ok {
		t.Errorf("Max(string) = (%q, %v), ожидалось (zebra, true)", got, ok)
	}
	if got, ok := Max([]Celsius{-1.5, -0.5}); got != -0.5 || !ok {
		t.Errorf("Max(Celsius) = (%v, %v), ожидалось (-0.5, true)", got, ok)
	}
	if got, ok := Max([]string{}); got != "" || ok {
		t.Errorf("Max(пусто) = (%q, %v), ожидалось (\"\", false)", got, ok)
	}
}

func TestMinBy(t *testing.T) {
	products := []Product{{"чай", 300}, {"кофе", 450}, {"вода", 50}, {"сок", 50}}
	got, ok := MinBy(products, func(p Product) int { return p.Price })
	if !ok || got.Name != "вода" {
		t.Errorf("MinBy(цена) = (%+v, %v), ожидалось вода (первая из самых дешёвых)", got, ok)
	}
	got, ok = MinBy(products, func(p Product) string { return p.Name })
	if !ok || got.Name != "вода" {
		t.Errorf("MinBy(имя) = (%+v, %v), ожидалось вода", got, ok)
	}
	if _, ok := MinBy([]Product{}, func(p Product) int { return p.Price }); ok {
		t.Errorf("MinBy(пусто) должен вернуть false")
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		v, lo, hi, want int
	}{
		{5, 0, 10, 5}, {-3, 0, 10, 0}, {42, 0, 10, 10}, {0, 0, 0, 0},
	}
	for _, tt := range tests {
		if got := Clamp(tt.v, tt.lo, tt.hi); got != tt.want {
			t.Errorf("Clamp(%d, %d, %d) = %d, ожидалось %d", tt.v, tt.lo, tt.hi, got, tt.want)
		}
	}
	if got := Clamp("m", "a", "k"); got != "k" {
		t.Errorf(`Clamp("m", "a", "k") = %q, ожидалось "k"`, got)
	}
	if got := Clamp(Celsius(-300), -273.15, 1e6); got != -273.15 {
		t.Errorf("Clamp(Celsius) = %v, ожидалось -273.15", got)
	}
}
