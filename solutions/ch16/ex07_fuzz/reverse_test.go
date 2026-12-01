package fuzz

import (
	"testing"
	"unicode/utf8"
)

// Эталонно правильный разворот — для проверки самой CheckReverse.
func goodReverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func byteReverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func TestCheckReverseAcceptsCorrect(t *testing.T) {
	for _, s := range []string{"", "a", "ab", "Hello, 世界", "привет", "🙂👍", "aaa"} {
		if err := CheckReverse(goodReverse, s); err != nil {
			t.Errorf("CheckReverse(правильный разворот, %q) = %v, ожидалось nil", s, err)
		}
	}
}

func TestCheckReverseCatchesBugs(t *testing.T) {
	tests := []struct {
		name string
		rev  func(string) string
		in   string
	}{
		{"разворот по байтам", byteReverse, "привет"},
		{"тождественная функция", func(s string) string { return s }, "ab"},
		{"теряет последнюю руну", func(s string) string {
			r := []rune(goodReverse(s))
			return string(r[:len(r)-1])
		}, "abc"},
		{"всегда пустая строка", func(string) string { return "" }, "x"},
		{"добавляет символ", func(s string) string { return goodReverse(s) + "!" }, "go"},
		{"ломает UTF-8", func(s string) string { return goodReverse(s) + "\xff" }, "go"},
		{"двойной разворот не совпадает", func(s string) string {
			// Первая/последняя руны на месте, число рун то же, но середина
			// перемешана не как при развороте.
			r := []rune(s)
			if len(r) < 4 {
				return goodReverse(s)
			}
			out := []rune(goodReverse(s))
			out[1], out[2] = out[2], out[1]
			return string(out)
		}, "abcde"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckReverse(tt.rev, tt.in); err == nil {
				t.Errorf("CheckReverse не заметила ошибку (%s) на входе %q", tt.name, tt.in)
			}
		})
	}
}

func TestCheckReverseSkipsInvalidUTF8(t *testing.T) {
	bad := "\xff\xfe"
	if utf8.ValidString(bad) {
		t.Fatal("тестовые данные должны быть некорректным UTF-8")
	}
	if err := CheckReverse(func(string) string { return "мусор" }, bad); err != nil {
		t.Errorf("для некорректного UTF-8 свойства не проверяются, а получено %v", err)
	}
}

// FuzzReverse — фазз-тест. При обычном go test выполняется только
// seed-корпус (f.Add); с флагом -fuzz движок генерирует новые входы.
func FuzzReverse(f *testing.F) {
	for _, seed := range []string{"", "a", "Hello, world", "привет", "Hello, 世界", "!12345"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if err := CheckReverse(Reverse, s); err != nil {
			t.Errorf("Reverse(%q) нарушает свойство: %v", s, err)
		}
	})
}
