package wc

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Counts
	}{
		{"пусто", "", Counts{}},
		{"одна строка", "hello world\n", Counts{Lines: 1, Words: 2, Bytes: 12, Runes: 12}},
		{"без перевода строки", "hello", Counts{Lines: 0, Words: 1, Bytes: 5, Runes: 5}},
		{"кириллица", "привет, мир", Counts{Lines: 0, Words: 2, Bytes: 20, Runes: 11}},
		{"много пробелов", "  a \t b  \n\n c  ", Counts{Lines: 2, Words: 3, Bytes: 15, Runes: 15}},
		{"только пробелы", " \t\n ", Counts{Lines: 1, Words: 0, Bytes: 4, Runes: 4}},
		{"эмодзи", "go 🚀\n", Counts{Lines: 1, Words: 2, Bytes: 8, Runes: 5}},
		{"неразрывный пробел", "a b", Counts{Lines: 0, Words: 2, Bytes: 4, Runes: 3}},
		{"некорректный UTF-8", "a\xffb c", Counts{Lines: 0, Words: 2, Bytes: 5, Runes: 5}},
		{"несколько строк", "one\ntwo three\nfour\n", Counts{Lines: 3, Words: 4, Bytes: 19, Runes: 19}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Count(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("Count(%q) неожиданная ошибка: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Count(%q) = %+v, ожидалось %+v", tt.in, got, tt.want)
			}
		})
	}
}

// Ридер, отдающий по одному байту, режет многобайтные руны пополам.
func TestCountOneByteReader(t *testing.T) {
	in := "Съешь же ещё этих мягких французских булок 🥐\nда выпей чаю\n"
	want := Counts{Lines: 2, Words: 11, Bytes: len(in), Runes: len([]rune(in))}
	got, err := Count(iotest.OneByteReader(strings.NewReader(in)))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if got != want {
		t.Errorf("Count(OneByteReader) = %+v, ожидалось %+v", got, want)
	}
}

func TestCountLarge(t *testing.T) {
	line := "the quick brown fox\n"
	in := strings.Repeat(line, 100_000)
	want := Counts{Lines: 100_000, Words: 400_000, Bytes: len(in), Runes: len(in)}
	got, err := Count(strings.NewReader(in))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if got != want {
		t.Errorf("Count(большой вход) = %+v, ожидалось %+v", got, want)
	}
}

func TestCountError(t *testing.T) {
	boom := errors.New("диск сломался")
	r := io.MultiReader(strings.NewReader("ab cd\n"), iotest.ErrReader(boom))
	got, err := Count(r)
	if !errors.Is(err, boom) {
		t.Fatalf("Count должен вернуть ошибку ридера, получено err=%v", err)
	}
	want := Counts{Lines: 1, Words: 2, Bytes: 6, Runes: 6}
	if got != want {
		t.Errorf("при ошибке Count должен вернуть насчитанное до неё: %+v, ожидалось %+v", got, want)
	}
}
