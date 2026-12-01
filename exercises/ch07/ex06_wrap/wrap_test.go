package wrap

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWrap(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  []string
	}{
		{
			"The quick brown fox jumps over the lazy dog", 10,
			[]string{"The quick", "brown fox", "jumps over", "the lazy", "dog"},
		},
		{
			"Съешь же ещё этих мягких французских булок", 12,
			[]string{"Съешь же ещё", "этих мягких", "французских", "булок"},
		},
		{"one two three", 100, []string{"one two three"}},
		{"one two three", 3, []string{"one", "two", "three"}},
		{"a b c d e", 3, []string{"a b", "c d", "e"}},
		{"supercalifragilistic is long", 5, []string{"supercalifragilistic", "is", "long"}},
		{"  много   пробелов\n\nи\tтабов  ", 20, []string{"много пробелов и", "табов"}},
		{"ровно десять", 12, []string{"ровно десять"}},
		{"ровно десять", 11, []string{"ровно", "десять"}},
		{"日本語 の テキスト", 5, []string{"日本語 の", "テキスト"}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%.20s/%d", tt.text, tt.width), func(t *testing.T) {
			got := Wrap(tt.text, tt.width)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Wrap(%q, %d) = %q, ожидалось %q", tt.text, tt.width, got, tt.want)
			}
		})
	}
}

func TestWrapEmpty(t *testing.T) {
	tests := []struct {
		text  string
		width int
	}{
		{"", 10},
		{"   \n\t ", 10},
		{"some text", 0},
		{"some text", -5},
	}
	for _, tt := range tests {
		if got := Wrap(tt.text, tt.width); got != nil {
			t.Errorf("Wrap(%q, %d) = %q, ожидался nil", tt.text, tt.width, got)
		}
	}
}

func TestWrapInvariants(t *testing.T) {
	text := strings.Repeat("Го — это язык программирования с открытым исходным кодом. ", 20)
	for _, width := range []int{8, 15, 30, 60} {
		lines := Wrap(text, width)
		if len(lines) == 0 {
			t.Fatalf("Wrap(длинный текст, %d) вернул пустой результат", width)
		}
		for _, line := range lines {
			n := utf8.RuneCountInString(line)
			if n > width && strings.Contains(line, " ") {
				t.Errorf("Wrap(..., %d): строка %q длиннее ширины (%d рун)", width, line, n)
			}
		}
		if got, want := strings.Join(lines, " "), strings.Join(strings.Fields(text), " "); got != want {
			t.Errorf("Wrap(..., %d): после склейки строк текст не совпадает с исходным", width)
		}
	}
}
