package registry

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type fake struct{ name string }

func (f fake) Name() string           { return f.name }
func (f fake) Encode(s string) string { return f.name + "(" + s + ")" }

// mustPanic проверяет, что f паникует, и что сообщение содержит want.
func mustPanic(t *testing.T, what, want string, f func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Errorf("%s: ожидалась паника", what)
			return
		}
		if !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("%s: паника %q должна содержать %q", what, fmt.Sprint(r), want)
		}
	}()
	f()
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry вернул nil")
	}
	if names := r.Names(); len(names) != 0 {
		t.Errorf("новый реестр: Names() = %v, ожидалось пусто", names)
	}
	r.Register(fake{"zeta"})
	r.Register(fake{"alpha"})
	c, ok := r.Lookup("alpha")
	if !ok || c == nil || c.Encode("x") != "alpha(x)" {
		t.Errorf(`Lookup("alpha") = (%v, %v)`, c, ok)
	}
	if _, ok := r.Lookup("nope"); ok {
		t.Errorf(`Lookup("nope") должен вернуть false`)
	}
	if got, want := r.Names(), []string{"alpha", "zeta"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %v, ожидалось %v (отсортировано)", got, want)
	}

	mustPanic(t, "повторная регистрация", "zeta", func() { r.Register(fake{"zeta"}) })
	mustPanic(t, "пустое имя", "empty name", func() { r.Register(fake{""}) })
	mustPanic(t, "nil-кодек", "nil", func() { r.Register(nil) })
}

func TestDefaultRegisteredInInit(t *testing.T) {
	for _, name := range []string{"base64", "reverse", "upper"} {
		if _, ok := Lookup(name); !ok {
			t.Errorf("встроенный кодек %q не зарегистрирован в init()", name)
		}
	}
	tests := []struct {
		codec, in, want string
	}{
		{"upper", "go", "GO"},
		{"reverse", "привет", "тевирп"},
		{"base64", "hello", "aGVsbG8="},
	}
	for _, tt := range tests {
		t.Run(tt.codec, func(t *testing.T) {
			c, ok := Lookup(tt.codec)
			if !ok {
				t.Fatalf("кодек %q не найден", tt.codec)
			}
			if c.Name() != tt.codec {
				t.Errorf("Name() = %q, ожидалось %q", c.Name(), tt.codec)
			}
			if got := c.Encode(tt.in); got != tt.want {
				t.Errorf("%s.Encode(%q) = %q, ожидалось %q", tt.codec, tt.in, got, tt.want)
			}
		})
	}
}

func TestEncodeWith(t *testing.T) {
	got, ok := EncodeWith("abc", "reverse", "upper")
	if !ok || got != "CBA" {
		t.Errorf(`EncodeWith("abc", reverse, upper) = (%q, %v), ожидалось ("CBA", true)`, got, ok)
	}
	got, ok = EncodeWith("abc")
	if !ok || got != "abc" {
		t.Errorf(`EncodeWith("abc") = (%q, %v), ожидалось ("abc", true)`, got, ok)
	}
	if _, ok := EncodeWith("abc", "upper", "rot13"); ok {
		t.Errorf("EncodeWith с неизвестным кодеком должен вернуть false")
	}
}

func TestConcurrentAccess(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			r.Register(fake{fmt.Sprintf("c%02d", i)})
		}()
		go func() {
			defer wg.Done()
			r.Lookup("c00")
			r.Names()
		}()
	}
	wg.Wait()
	if n := len(r.Names()); n != 20 {
		t.Errorf("после параллельной регистрации %d кодеков, ожидалось 20", n)
	}
}
