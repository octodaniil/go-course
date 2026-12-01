package concat

import (
	"strings"
	"testing"
)

// sink — глобальная переменная, чтобы компилятор не выкинул вызов
// и результат гарантированно «убегал» в кучу (как в реальном коде).
var sink string

func TestFormatList(t *testing.T) {
	tests := []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"яблоки"}, "яблоки"},
		{[]string{"яблоки", "груши"}, "яблоки и груши"},
		{[]string{"яблоки", "груши", "сливы"}, "яблоки, груши и сливы"},
		{[]string{"a", "b", "c", "d"}, "a, b, c и d"},
		{[]string{"", ""}, " и "},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.in, "|"), func(t *testing.T) {
			if got := FormatList(tt.in); got != tt.want {
				t.Errorf("FormatList(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFormatListAllocs(t *testing.T) {
	items := make([]string, 50)
	for i := range items {
		items[i] = strings.Repeat("x", i%7+1)
	}
	if FormatList(items) == "" {
		t.Fatal("FormatList вернула пустую строку для 50 элементов")
	}
	allocs := testing.AllocsPerRun(100, func() { sink = FormatList(items) })
	if allocs > 1 {
		t.Errorf("FormatList(50 элементов): %.0f аллокаций на вызов, допустимо не больше 1", allocs)
	}
}

func TestBuildQuery(t *testing.T) {
	tests := []struct {
		name string
		in   [][2]string
		want string
	}{
		{"пусто", nil, ""},
		{"одна пара", [][2]string{{"q", "go"}}, "q=go"},
		{"три пары", [][2]string{{"q", "go"}, {"page", "2"}, {"lang", "ru"}}, "q=go&page=2&lang=ru"},
		{"пустое значение", [][2]string{{"debug", ""}}, "debug="},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildQuery(tt.in); got != tt.want {
				t.Errorf("BuildQuery(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBuildQueryAllocs(t *testing.T) {
	params := make([][2]string, 30)
	for i := range params {
		params[i] = [2]string{"key", "value"}
	}
	if BuildQuery(params) == "" {
		t.Fatal("BuildQuery вернула пустую строку для 30 пар")
	}
	allocs := testing.AllocsPerRun(100, func() { sink = BuildQuery(params) })
	if allocs > 1 {
		t.Errorf("BuildQuery(30 пар): %.0f аллокаций на вызов, допустимо не больше 1", allocs)
	}
}
