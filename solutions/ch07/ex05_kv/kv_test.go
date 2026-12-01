package kv

import (
	"maps"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string]string
	}{
		{"пустой ввод", "", map[string]string{}},
		{"одна пара", "a=1", map[string]string{"a": "1"}},
		{"пробелы", "  host  =  localhost  ", map[string]string{"host": "localhost"}},
		{
			"пример",
			"# комментарий\nhost = localhost\nport=8080\n\ngreeting = \"Привет, мир!\"\nurl = http://example.com/?a=1&b=2\n",
			map[string]string{
				"host":     "localhost",
				"port":     "8080",
				"greeting": "Привет, мир!",
				"url":      "http://example.com/?a=1&b=2",
			},
		},
		{"комментарий с отступом", "   # x = 1\ny=2", map[string]string{"y": "2"}},
		{"пустое значение", "empty=", map[string]string{"empty": ""}},
		{"пустые кавычки", `q=""`, map[string]string{"q": ""}},
		{"escape в кавычках", `msg = "line1\nline2 \"quoted\""`, map[string]string{"msg": "line1\nline2 \"quoted\""}},
		{"пробелы внутри кавычек сохраняются", `pad = "  x  "`, map[string]string{"pad": "  x  "}},
		{"последнее побеждает", "k=1\nk=2\nk=3", map[string]string{"k": "3"}},
		{"Windows-переводы строк", "a=1\r\nb=2\r\n", map[string]string{"a": "1", "b": "2"}},
		{"кириллический ключ", "имя = Гофер", map[string]string{"имя": "Гофер"}},
		{"только пробелы", "  \n\t\n", map[string]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.in)
			if err != nil {
				t.Fatalf("Parse(%q) вернул ошибку: %v", tt.in, err)
			}
			if got == nil {
				t.Fatalf("Parse(%q) вернул nil map, ожидалась %v", tt.in, tt.want)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("Parse(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantLine string
	}{
		{"нет =", "a=1\nb=2\njustkey\n", "строка 3"},
		{"пустой ключ", "= value", "строка 1"},
		{"пустой ключ с пробелами", "x=1\n   =2", "строка 2"},
		{"незакрытая кавычка", "# c\n\nmsg = \"abc", "строка 3"},
		{"плохой escape", `s = "\q"`, "строка 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.in)
			if err == nil {
				t.Fatalf("Parse(%q) = %q, nil; ожидалась ошибка", tt.in, got)
			}
			if got != nil {
				t.Errorf("Parse(%q) при ошибке должен вернуть nil map, а вернул %q", tt.in, got)
			}
			if !strings.Contains(err.Error(), tt.wantLine) {
				t.Errorf("Parse(%q): текст ошибки %q должен содержать %q", tt.in, err.Error(), tt.wantLine)
			}
		})
	}
}
