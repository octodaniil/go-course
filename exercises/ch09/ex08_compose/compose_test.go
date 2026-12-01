package compose

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

// spyCloser запоминает, сколько раз и в каком порядке его закрывали.
type spyCloser struct {
	name  string
	log   *[]string
	err   error
	calls int
}

func (s *spyCloser) Close() error {
	s.calls++
	if s.log != nil {
		*s.log = append(*s.log, s.name)
	}
	return s.err
}

func TestNewReadCloser(t *testing.T) {
	c := &spyCloser{name: "file"}
	rc := NewReadCloser(strings.NewReader("данные"), c)
	if rc == nil {
		t.Fatal("NewReadCloser вернул nil")
	}
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("неожиданная ошибка чтения: %v", err)
	}
	if string(got) != "данные" {
		t.Errorf("прочитано %q, ожидалось %q", got, "данные")
	}
	if c.calls != 0 {
		t.Errorf("Close вызван %d раз до вызова rc.Close(), ожидалось 0", c.calls)
	}
	if err := rc.Close(); err != nil {
		t.Errorf("rc.Close() = %v, ожидалось nil", err)
	}
	if c.calls != 1 {
		t.Errorf("исходный Close вызван %d раз, ожидалось 1", c.calls)
	}
}

func TestNewReadCloserError(t *testing.T) {
	boom := errors.New("boom")
	rc := NewReadCloser(strings.NewReader(""), &spyCloser{err: boom})
	if rc == nil {
		t.Fatal("NewReadCloser вернул nil")
	}
	if err := rc.Close(); err != boom {
		t.Errorf("rc.Close() = %v, ожидалась ошибка исходного Closer %v", err, boom)
	}
}

func TestNewReadCloserNilCloser(t *testing.T) {
	rc := NewReadCloser(strings.NewReader("x"), nil)
	if rc == nil {
		t.Fatal("NewReadCloser вернул nil")
	}
	if err := rc.Close(); err != nil {
		t.Errorf("rc.Close() с nil-Closer = %v, ожидалось nil", err)
	}
}

func TestCloseAll(t *testing.T) {
	e2 := errors.New("e2")
	e3 := errors.New("e3")
	tests := []struct {
		name      string
		errs      []error // ошибка каждого Closer по порядку
		wantOrder []string
		wantErr   error
	}{
		{"без ошибок", []error{nil, nil, nil}, []string{"c3", "c2", "c1"}, nil},
		{"одна ошибка", []error{nil, e2, nil}, []string{"c3", "c2", "c1"}, e2},
		{"первая по порядку закрытия", []error{nil, e2, e3}, []string{"c3", "c2", "c1"}, e3},
		{"пусто", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var order []string
			var closers []io.Closer
			for i, e := range tt.errs {
				closers = append(closers, &spyCloser{name: "c" + string(rune('1'+i)), log: &order, err: e})
			}
			err := CloseAll(closers...)
			if err != tt.wantErr {
				t.Errorf("CloseAll() = %v, ожидалось %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(order, tt.wantOrder) {
				t.Errorf("порядок закрытия %v, ожидалось %v (обратный, как у defer)", order, tt.wantOrder)
			}
		})
	}
}

func TestCloseAllSkipsNil(t *testing.T) {
	var order []string
	c := &spyCloser{name: "c", log: &order}
	if err := CloseAll(nil, c, nil); err != nil {
		t.Errorf("CloseAll(nil, c, nil) = %v, ожидалось nil", err)
	}
	if c.calls != 1 {
		t.Errorf("Close вызван %d раз, ожидалось 1", c.calls)
	}
}

func TestOnlyWriter(t *testing.T) {
	var buf bytes.Buffer
	w := OnlyWriter(&buf)
	if w == nil {
		t.Fatal("OnlyWriter вернул nil")
	}
	if _, ok := w.(io.ReaderFrom); ok {
		t.Error("результат OnlyWriter реализует io.ReaderFrom, а должен скрывать все методы, кроме Write")
	}
	if _, ok := w.(io.StringWriter); ok {
		t.Error("результат OnlyWriter реализует io.StringWriter, а должен скрывать все методы, кроме Write")
	}
	if _, ok := w.(*bytes.Buffer); ok {
		t.Error("OnlyWriter вернул исходный *bytes.Buffer, а должен обернуть его")
	}
	n, err := io.WriteString(w, "привет")
	if err != nil || n != len("привет") {
		t.Errorf("WriteString = (%d, %v), ожидалось (%d, nil)", n, err, len("привет"))
	}
	if buf.String() != "привет" {
		t.Errorf("в буфер записано %q, ожидалось %q", buf.String(), "привет")
	}
}

func TestGreeterFake(t *testing.T) {
	// Проверяем через утверждение типа, а не на этапе компиляции, чтобы
	// заготовка компилировалась.
	var x any = greeterFake{name: "Аня"}
	g, ok := x.(Greeter)
	if !ok {
		t.Fatal("greeterFake не реализует Greeter: встрой интерфейс Greeter в структуру")
	}
	if got := Greet(g); got != "Привет, Аня!" {
		t.Errorf("Greet(greeterFake{name: \"Аня\"}) = %q, ожидалось %q", got, "Привет, Аня!")
	}
}
