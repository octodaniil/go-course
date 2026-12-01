package caesar

import (
	"fmt"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		in    string
		shift int
		want  string
	}{
		{"Hello, World!", 3, "Khoor, Zruog!"},
		{"xyz", 3, "abc"},
		{"XYZ", 3, "ABC"},
		{"abc", -1, "zab"},
		{"abc", 26, "abc"},
		{"abc", 27, "bcd"},
		{"abc", -27, "zab"},
		{"Привет", 1, "Рсйгжу"},
		{"абв эюя", 3, "где абв"},
		{"Я", 1, "А"},
		{"ёлка Ёж", 1, "ёмлб Ёз"},
		{"Go 1.23 — 😀", 13, "Tb 1.23 — 😀"},
		{"", 5, ""},
		{"日本", 7, "日本"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/%d", tt.in, tt.shift), func(t *testing.T) {
			if got := Encode(tt.in, tt.shift); got != tt.want {
				t.Errorf("Encode(%q, %d) = %q, ожидалось %q", tt.in, tt.shift, got, tt.want)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		in    string
		shift int
		want  string
	}{
		{"Khoor, Zruog!", 3, "Hello, World!"},
		{"Рсйгжу", 1, "Привет"},
		{"где абв", 3, "абв эюя"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := Decode(tt.in, tt.shift); got != tt.want {
				t.Errorf("Decode(%q, %d) = %q, ожидалось %q", tt.in, tt.shift, got, tt.want)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	texts := []string{
		"The quick brown fox jumps over the lazy dog",
		"Съешь же ещё этих мягких французских булок, да выпей чаю!",
		"MiXeD рЕгИсТр 123",
	}
	for _, s := range texts {
		for _, k := range []int{1, 5, 13, 25, 31, 32, 100, -7, -100} {
			enc := Encode(s, k)
			if got := Decode(enc, k); got != s {
				t.Errorf("Decode(Encode(%q, %d), %d) = %q, ожидалось исходное", s, k, k, got)
			}
		}
	}
	if Encode(texts[0], 1) == texts[0] {
		t.Errorf("Encode(%q, 1) не изменил строку", texts[0])
	}
}
