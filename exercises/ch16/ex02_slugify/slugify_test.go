package slugify

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"простой", "hello world", "hello-world"},
		{"заглавные", "Hello World", "hello-world"},
		{"пунктуация", "Hello, World!", "hello-world"},
		{"несколько пробелов", "a   b", "a-b"},
		{"дефисы и пробелы", "Go -- the language", "go-the-language"},
		{"края", "  --trim me--  ", "trim-me"},
		{"цифры", "Go 1.23 released", "go-1-23-released"},
		{"кириллица", "Привет, мир", "привет-мир"},
		{"смешанный алфавит", "  Go -- лучший язык  ", "go-лучший-язык"},
		{"эмодзи", "I ❤ Go", "i-go"},
		{"только мусор", "!!!", ""},
		{"пустая строка", "", ""},
		{"немецкий", "Straße Über", "straße-über"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Slugify(tt.in); got != tt.want {
				t.Errorf("Slugify(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}
