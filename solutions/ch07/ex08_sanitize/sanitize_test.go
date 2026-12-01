package sanitize

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		bad  int
	}{
		{"ascii", "hello", "hello", 0},
		{"кириллица", "привет", "привет", 0},
		{"эмодзи", "😀!", "😀!", 0},
		{"два плохих байта", "a\xff\xfeb", "a��b", 2},
		{"настоящий символ замены", "x�y", "x�y", 0},
		{"суррогат", "\xed\xa0\x80", "���", 3},
		{"обрыв в конце", "при\xd0", "при�", 1},
		{"обрыв в середине", "a\xe2\x82b", "a��b", 2},
		{"лишний байт-продолжение", "ж\xb6", "ж�", 1},
		{"overlong", "\xc0\xaf", "��", 2},
		{"пустая", "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, bad := Sanitize([]byte(tt.in))
			if got != tt.want || bad != tt.bad {
				t.Errorf("Sanitize(%q) = %q, %d; ожидалось %q, %d", tt.in, got, bad, tt.want, tt.bad)
			}
			if !utf8.ValidString(got) {
				t.Errorf("Sanitize(%q) вернула невалидный UTF-8: %q", tt.in, got)
			}
		})
	}
}

func TestSanitizeMatchesRange(t *testing.T) {
	// Результат должен совпадать с тем, что даёт range по строке.
	in := "ok \xff\xfe мир \xe2\x82 € \xed\xa0\x80 end"
	var sb strings.Builder
	for _, r := range in {
		sb.WriteRune(r)
	}
	got, _ := Sanitize([]byte(in))
	if got != sb.String() {
		t.Errorf("Sanitize(%q) = %q, ожидалось %q (как у range)", in, got, sb.String())
	}
}

func TestCompletePrefix(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"при", 6},
		{"при\xd0", 6},
		{"ab\xe2\x82", 2},
		{"ab\xe2", 2},
		{"ab€", 5},
		{"😀", 4},
		{"\xf0\x9f\x98", 0},
		{"a\xff", 2},
		{"a\xffb\xd0", 3},
		{"", 0},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := CompletePrefix([]byte(tt.in)); got != tt.want {
				t.Errorf("CompletePrefix(%q) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		})
	}
}
