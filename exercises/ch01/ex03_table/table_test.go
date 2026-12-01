package table

import "testing"

func TestHeader(t *testing.T) {
	want := "Товар       | Кол|     Цена"
	if got := Header(); got != want {
		t.Errorf("Header() =\n  %q\nожидалось\n  %q", got, want)
	}
}

func TestRow(t *testing.T) {
	tests := []struct {
		name  string
		item  string
		qty   int
		price float64
		want  string
	}{
		{"короткое название", "Хлеб", 2, 45.5, "Хлеб        |   2|    45.50"},
		{"обрезка длинного", "Молоко ультрапастеризованное", 1, 89.9, "Молоко ультр|   1|    89.90"},
		{"округление цены", "Сыр", 10, 1234.567, "Сыр         |  10|  1234.57"},
		{"широкое число не обрезается", "Big", 12345, 0, "Big         |12345|     0.00"},
		{"пустая строка", "", 0, 0, "            |   0|     0.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Row(tt.item, tt.qty, tt.price)
			if got != tt.want {
				t.Errorf("Row(%q, %d, %v) =\n  %q\nожидалось\n  %q", tt.item, tt.qty, tt.price, got, tt.want)
			}
		})
	}
}
