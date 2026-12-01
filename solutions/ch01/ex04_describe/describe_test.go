package describe

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"int", 42, "int: 42"},
		{"string", "привет", "string: привет"},
		{"float64", 3.5, "float64: 3.5"},
		{"bool", true, "bool: true"},
		{"срез", []int{1, 2, 3}, "[]int: [1 2 3]"},
		{"структура", Point{X: 1, Y: -2}, "describe.Point: {1 -2}"},
		{"nil", nil, "<nil>: <nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.in); got != tt.want {
				t.Errorf("Describe(%#v) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGoSyntax(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"строка", "hi", `"hi"`},
		{"int", 7, "7"},
		{"срез", []int{1, 2}, "[]int{1, 2}"},
		{"структура", Point{X: 3, Y: 4}, "describe.Point{X:3, Y:4}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GoSyntax(tt.in); got != tt.want {
				t.Errorf("GoSyntax(%v) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFields(t *testing.T) {
	tests := []struct {
		in   Point
		want string
	}{
		{Point{X: 1, Y: 2}, "{X:1 Y:2}"},
		{Point{}, "{X:0 Y:0}"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := Fields(tt.in); got != tt.want {
				t.Errorf("Fields(%v) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}
