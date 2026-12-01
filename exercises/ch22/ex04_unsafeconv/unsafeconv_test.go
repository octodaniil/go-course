package unsafeconv

import (
	"strings"
	"testing"
	"unsafe"
)

var (
	sinkS string
	sinkB []byte
	sinkT bool
)

func TestBytesToString(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{"ascii", []byte("hello")},
		{"кириллица", []byte("привет, мир")},
		{"один байт", []byte{'x'}},
		{"большой", []byte(strings.Repeat("go", 5000))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BytesToString(tt.in)
			if got != string(tt.in) {
				t.Fatalf("BytesToString(%q) = %q", tt.in, got)
			}
			if unsafe.StringData(got) != &tt.in[0] {
				t.Errorf("BytesToString(%q): строка не разделяет память со срезом — данные скопированы", tt.in)
			}
		})
	}
	if got := BytesToString(nil); got != "" {
		t.Errorf("BytesToString(nil) = %q, ожидалась пустая строка", got)
	}
	if got := BytesToString([]byte{}); got != "" {
		t.Errorf("BytesToString([]byte{}) = %q, ожидалась пустая строка", got)
	}
}

func TestBytesToStringSharesMemory(t *testing.T) {
	// Демонстрация контракта: изменение среза видно в строке.
	// Именно поэтому после конвертации срез менять НЕЛЬЗЯ.
	b := []byte("cat")
	s := BytesToString(b)
	b[0] = 'b'
	if s != "bat" {
		t.Errorf("после b[0] = 'b' строка = %q, ожидалось %q (память должна быть общей)", s, "bat")
	}
}

func TestStringToBytes(t *testing.T) {
	for _, s := range []string{"hello", "привет", "x", strings.Repeat("ab", 3000)} {
		got := StringToBytes(s)
		if string(got) != s {
			t.Fatalf("StringToBytes(%q) = %q", s, got)
		}
		if len(got) != len(s) || cap(got) != len(s) {
			t.Errorf("StringToBytes(%q): len=%d cap=%d, ожидалось len=cap=%d", s, len(got), cap(got), len(s))
		}
		if len(got) > 0 && &got[0] != unsafe.StringData(s) {
			t.Errorf("StringToBytes(%q): срез не указывает на байты строки — данные скопированы", s)
		}
	}
	if got := StringToBytes(""); len(got) != 0 {
		t.Errorf("StringToBytes(\"\") = %q, ожидался пустой срез", got)
	}
}

func TestAppendDoesNotCorruptString(t *testing.T) {
	// cap == len, поэтому append обязан выделить новый массив.
	s := strings.Repeat("z", 10)
	b := append(StringToBytes(s), '!')
	b[0] = 'A'
	if s != "zzzzzzzzzz" {
		t.Errorf("append к результату StringToBytes испортил строку: %q", s)
	}
}

func TestNoAllocs(t *testing.T) {
	b := []byte("some bytes to convert")
	s := "some string to convert"
	if a := testing.AllocsPerRun(100, func() { sinkS = BytesToString(b) }); a != 0 {
		t.Errorf("BytesToString: %.0f аллокаций, ожидалось 0", a)
	}
	if a := testing.AllocsPerRun(100, func() { sinkB = StringToBytes(s) }); a != 0 {
		t.Errorf("StringToBytes: %.0f аллокаций, ожидалось 0", a)
	}
	if a := testing.AllocsPerRun(100, func() { sinkT = Equal(b, s) }); a != 0 {
		t.Errorf("Equal: %.0f аллокаций, ожидалось 0", a)
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		b    []byte
		s    string
		want bool
	}{
		{[]byte("go"), "go", true},
		{[]byte("go"), "Go", false},
		{nil, "", true},
		{[]byte("привет"), "привет", true},
		{[]byte("abc"), "abcd", false},
	}
	for _, tt := range tests {
		if got := Equal(tt.b, tt.s); got != tt.want {
			t.Errorf("Equal(%q, %q) = %v, ожидалось %v", tt.b, tt.s, got, tt.want)
		}
	}
}
