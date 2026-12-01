package stringer

import (
	"fmt"
	"testing"
)

func TestStringers(t *testing.T) {
	tests := []struct {
		name string
		v    any
		want string
	}{
		{"loopback", IPAddr{127, 0, 0, 1}, "127.0.0.1"},
		{"google dns", IPAddr{8, 8, 8, 8}, "8.8.8.8"},
		{"нулевой адрес", IPAddr{}, "0.0.0.0"},
		{"указатель на IPAddr", &IPAddr{10, 0, 0, 255}, "10.0.0.255"},
		{"температура", Celsius(21.5), "21.5°C"},
		{"отрицательная температура", Celsius(-3.14), "-3.1°C"},
		{"ноль градусов", Celsius(0), "0.0°C"},
		{"точка", Point{1, 2}, "(1, 2)"},
		{"указатель на точку", &Point{-5, 7}, "(-5, 7)"},
		{"путь", Path{{0, 0}, {1, 2}, {3, 3}}, "(0, 0) -> (1, 2) -> (3, 3)"},
		{"путь из одной точки", Path{{4, 2}}, "(4, 2)"},
		{"пустой путь", Path{}, "<empty>"},
		{"nil-путь", Path(nil), "<empty>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// fmt.Sprint сам находит метод String() через fmt.Stringer.
			if got := fmt.Sprint(tt.v); got != tt.want {
				t.Errorf("fmt.Sprint(%#v) = %q, ожидалось %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestStringerInterface(t *testing.T) {
	// Все типы должны реализовывать fmt.Stringer.
	values := []any{IPAddr{}, Celsius(0), Point{}, Path{}}
	for _, v := range values {
		if _, ok := v.(fmt.Stringer); !ok {
			t.Errorf("%T не реализует fmt.Stringer", v)
		}
	}
}

func TestInsideContainers(t *testing.T) {
	// fmt вызывает String() и для элементов среза и map.
	got := fmt.Sprint([]Celsius{1, 2.26})
	if want := "[1.0°C 2.3°C]"; got != want {
		t.Errorf("fmt.Sprint([]Celsius{1, 2.26}) = %q, ожидалось %q", got, want)
	}
	got = fmt.Sprintf("сервер %v, точка %s", IPAddr{192, 168, 0, 1}, Point{3, 4})
	if want := "сервер 192.168.0.1, точка (3, 4)"; got != want {
		t.Errorf("Sprintf = %q, ожидалось %q", got, want)
	}
}
