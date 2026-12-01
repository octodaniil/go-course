package format

import "testing"

func TestPerson(t *testing.T) {
	tests := []struct {
		name   string
		age    int
		height float64
		want   string
	}{
		{"Анна", 30, 1.68, `Имя: "Анна", возраст: 30, рост: 1.68 м`},
		{"Bob", 7, 1.2, `Имя: "Bob", возраст: 7, рост: 1.20 м`},
		{"Игорь", 45, 1.875, `Имя: "Игорь", возраст: 45, рост: 1.88 м`},
		{`Д"Артаньян`, 20, 1.7, `Имя: "Д\"Артаньян", возраст: 20, рост: 1.70 м`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Person(tt.name, tt.age, tt.height)
			if got != tt.want {
				t.Errorf("Person(%q, %d, %v) =\n  %s\nожидалось\n  %s", tt.name, tt.age, tt.height, got, tt.want)
			}
		})
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		part, total int
		want        string
	}{
		{1, 4, "25.0%"},
		{1, 3, "33.3%"},
		{2, 3, "66.7%"},
		{5, 5, "100.0%"},
		{0, 10, "0.0%"},
		{3, 0, "0.0%"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := Percent(tt.part, tt.total); got != tt.want {
				t.Errorf("Percent(%d, %d) = %q, ожидалось %q", tt.part, tt.total, got, tt.want)
			}
		})
	}
}
