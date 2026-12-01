package rotreader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRot13Byte(t *testing.T) {
	tests := []struct{ in, want byte }{
		{'a', 'n'}, {'n', 'a'}, {'z', 'm'}, {'A', 'N'}, {'M', 'Z'}, {'Z', 'M'},
		{'0', '0'}, {' ', ' '}, {'!', '!'}, {0xD0, 0xD0},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.in), func(t *testing.T) {
			if got := Rot13(tt.in); got != tt.want {
				t.Errorf("Rot13(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRot13Reader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"классика", "Lbh penpxrq gur pbqr!", "You cracked the code!"},
		{"пусто", "", ""},
		{"кириллица не меняется", "Привет, Go!", "Привет, Tb!"},
		{"цифры и знаки", "abc-123_XYZ", "nop-123_KLM"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := io.ReadAll(NewRot13Reader(strings.NewReader(tt.in)))
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("rot13(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRot13ReaderSmallChunks(t *testing.T) {
	// Источник отдаёт по одному байту — Reader должен корректно работать
	// с любыми размерами порций.
	src := iotest.OneByteReader(strings.NewReader("Hello, World"))
	got, err := io.ReadAll(NewRot13Reader(src))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if want := "Uryyb, Jbeyq"; string(got) != want {
		t.Errorf("получено %q, ожидалось %q", got, want)
	}
}

func TestRot13ReaderDataWithError(t *testing.T) {
	// iotest.DataErrReader возвращает последние данные вместе с io.EOF.
	// Эти данные тоже должны быть преобразованы.
	src := iotest.DataErrReader(strings.NewReader("abc"))
	got, err := io.ReadAll(NewRot13Reader(src))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if string(got) != "nop" {
		t.Errorf("получено %q, ожидалось %q", got, "nop")
	}
}

func TestRot13Twice(t *testing.T) {
	in := "The Quick Brown Fox Jumps Over The Lazy Dog"
	r := NewRot13Reader(NewRot13Reader(strings.NewReader(in)))
	got, _ := io.ReadAll(r)
	if string(got) != in {
		t.Errorf("двойной rot13 = %q, ожидалось исходное %q", got, in)
	}
}

func TestCountingWriter(t *testing.T) {
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}
	fmt.Fprintf(cw, "привет, %s", "мир") // 20 байт в UTF-8
	io.WriteString(cw, "!")
	if buf.String() != "привет, мир!" {
		t.Errorf("в буфер записано %q, ожидалось %q", buf.String(), "привет, мир!")
	}
	if cw.N != 21 {
		t.Errorf("N = %d, ожидалось 21", cw.N)
	}

	// io.Copy через ROT13 в счётчик.
	cw2 := &CountingWriter{W: io.Discard}
	n, err := io.Copy(cw2, NewRot13Reader(strings.NewReader("hello")))
	if err != nil || n != 5 || cw2.N != 5 {
		t.Errorf("io.Copy: n=%d err=%v N=%d, ожидалось n=5 err=nil N=5", n, err, cw2.N)
	}
}

type failingWriter struct{ limit int }

var errDiskFull = errors.New("disk full")

func (f *failingWriter) Write(p []byte) (int, error) {
	if len(p) > f.limit {
		n := f.limit
		f.limit = 0
		return n, errDiskFull
	}
	f.limit -= len(p)
	return len(p), nil
}

func TestCountingWriterError(t *testing.T) {
	cw := &CountingWriter{W: &failingWriter{limit: 3}}
	n, err := cw.Write([]byte("hello"))
	if !errors.Is(err, errDiskFull) {
		t.Errorf("ошибка = %v, ожидалось %v", err, errDiskFull)
	}
	if n != 3 || cw.N != 3 {
		t.Errorf("n=%d N=%d, ожидалось n=3 N=3 (считаются только записанные байты)", n, cw.N)
	}
}
