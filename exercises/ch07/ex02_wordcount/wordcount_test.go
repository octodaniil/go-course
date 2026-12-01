package wordcount

import "testing"

func TestCount(t *testing.T) {
	tests := []struct {
		in                  string
		runes, words, lines int
	}{
		{"", 0, 0, 0},
		{"Привет, мир!", 12, 2, 1},
		{"a\nb\n", 4, 2, 2},
		{"a\nb", 3, 2, 2},
		{"one-two  three", 14, 3, 1},
		{"\n\n", 2, 0, 2},
		{"   ", 3, 0, 1},
		{"日本語 テキスト", 8, 2, 1},
		{"Go1.23 вышел в 2024", 19, 5, 1},
		{"😀 smile", 7, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			r, w, l := Count(tt.in)
			if r != tt.runes || w != tt.words || l != tt.lines {
				t.Errorf("Count(%q) = %d, %d, %d; ожидалось %d, %d, %d",
					tt.in, r, w, l, tt.runes, tt.words, tt.lines)
			}
		})
	}
}

func TestLongestWord(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Я изучаю язык Go", "изучаю"},
		{"", ""},
		{"... !!!", ""},
		{"кот собака", "собака"},
		{"abc где", "abc"},         // одинаковая длина в рунах — первое
		{"дома home", "дома"},      // «дома» — 4 руны (8 байт), «home» — тоже 4 руны: первое
		{"дом home", "home"},       // «дом» — 6 байт, но всего 3 руны; «home» — 4 руны
		{"дом hom", "дом"},         // 3 руны против 3 рун — первое
		{"Hello, world!", "Hello"}, // знаки препинания — не часть слова
		{"x1234 y12", "x1234"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := LongestWord(tt.in); got != tt.want {
				t.Errorf("LongestWord(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}
