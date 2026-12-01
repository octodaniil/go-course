package logparse

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("плохое время в тесте: %v", err)
	}
	return tm
}

func TestParseOK(t *testing.T) {
	log := `# лог сервиса
2024-03-01T10:00:00Z INFO сервер запущен на :8080
2024-03-01T10:00:01Z DEBUG   конфиг   загружен

2024-03-01T09:59:00Z WARN медленный диск
2024-03-01T13:00:05+03:00 ERROR база недоступна: timeout

2024-03-01T10:30:00Z ERROR повторная ошибка
2024-03-01T10:31:00Z INFO
`
	got, err := Parse(strings.NewReader(log))
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	if got.Total != 6 {
		t.Errorf("Total = %d, ожидалось 6", got.Total)
	}
	wantLevels := map[string]int{"INFO": 2, "DEBUG": 1, "WARN": 1, "ERROR": 2}
	if !maps.Equal(got.ByLevel, wantLevels) {
		t.Errorf("ByLevel = %v, ожидалось %v", got.ByLevel, wantLevels)
	}
	if want := mustTime(t, "2024-03-01T09:59:00Z"); !got.First.Equal(want) {
		t.Errorf("First = %v, ожидалось %v", got.First, want)
	}
	if want := mustTime(t, "2024-03-01T10:31:00Z"); !got.Last.Equal(want) {
		t.Errorf("Last = %v, ожидалось %v", got.Last, want)
	}
	wantErrs := []string{"база недоступна: timeout", "повторная ошибка"}
	if !slices.Equal(got.Errors, wantErrs) {
		t.Errorf("Errors = %q, ожидалось %q", got.Errors, wantErrs)
	}
}

func TestParseEmpty(t *testing.T) {
	for _, in := range []string{"", "\n\n", "# только комментарий\n"} {
		got, err := Parse(strings.NewReader(in))
		if err != nil {
			t.Errorf("Parse(%q): неожиданная ошибка %v", in, err)
		}
		if got.Total != 0 || len(got.ByLevel) != 0 || len(got.Errors) != 0 {
			t.Errorf("Parse(%q) = %+v, ожидалась пустая статистика", in, got)
		}
	}
}

func TestParseMessageSpaces(t *testing.T) {
	got, err := Parse(strings.NewReader("2024-01-01T00:00:00Z ERROR a  b   c\n"))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if want := []string{"a  b   c"}; !slices.Equal(got.Errors, want) {
		t.Errorf("Errors = %q, ожидалось %q (пробелы внутри сообщения сохраняются)", got.Errors, want)
	}
}

func TestParseLongLine(t *testing.T) {
	msg := strings.Repeat("x", 200_000)
	in := "2024-01-01T00:00:00Z ERROR " + msg + "\n2024-01-01T00:00:01Z INFO ok\n"
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("строка в 200 КБ должна разбираться, ошибка: %v", err)
	}
	if got.Total != 2 || len(got.Errors) != 1 || len(got.Errors[0]) != len(msg) {
		t.Errorf("длинная строка разобрана неверно: Total=%d, len(Errors)=%d", got.Total, len(got.Errors))
	}
}

func TestParseMalformed(t *testing.T) {
	tests := []struct {
		name string
		in   string
		line string
	}{
		{"одно поле", "2024-01-01T00:00:00Z\n", "строка 1"},
		{"плохое время", "# c\n\n01.01.2024 INFO привет\n", "строка 3"},
		{"неизвестный уровень", "2024-01-01T00:00:00Z INFO ok\n2024-01-01T00:00:00Z FATAL ой\n", "строка 2"},
		{"уровень строчными", "2024-01-01T00:00:00Z info ok\n", "строка 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.in))
			if err == nil {
				t.Fatalf("Parse(%q): ожидалась ошибка", tt.in)
			}
			if !errors.Is(err, ErrMalformed) {
				t.Errorf("ошибка %q должна оборачивать ErrMalformed", err)
			}
			if !strings.Contains(err.Error(), tt.line) {
				t.Errorf("ошибка %q должна содержать %q", err, tt.line)
			}
		})
	}
}
