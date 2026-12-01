package counter

import (
	"errors"
	"fmt"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		cname   string
		step    int
		wantErr error
		wantMsg string
	}{
		{"корректный", "hits", 2, nil, ""},
		{"пустое имя", "", 1, ErrEmptyName, "counter: empty name"},
		{"нулевой шаг", "x", 0, ErrBadStep, "counter: step must be positive: got 0"},
		{"отрицательный шаг", "x", -3, ErrBadStep, "counter: step must be positive: got -3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New(tt.cname, tt.step)
			if tt.wantErr == nil {
				if err != nil || c == nil {
					t.Fatalf("New(%q, %d) = (%v, %v), ожидался счётчик без ошибки", tt.cname, tt.step, c, err)
				}
				return
			}
			if c != nil {
				t.Errorf("New(%q, %d): при ошибке счётчик должен быть nil", tt.cname, tt.step)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("New(%q, %d): errors.Is(%v, %v) = false", tt.cname, tt.step, err, tt.wantErr)
			}
			if err != nil && err.Error() != tt.wantMsg {
				t.Errorf("New(%q, %d): текст %q, ожидалось %q", tt.cname, tt.step, err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestCounterMethods(t *testing.T) {
	c, err := New("visits", 5)
	if err != nil || c == nil {
		t.Fatalf("New: (%v, %v)", c, err)
	}
	if c.Name() != "visits" || c.Value() != 0 {
		t.Errorf("новый счётчик: Name=%q Value=%d, ожидалось visits и 0", c.Name(), c.Value())
	}
	for i, want := range []int{5, 10, 15} {
		if got := c.Inc(); got != want {
			t.Errorf("Inc() #%d = %d, ожидалось %d", i+1, got, want)
		}
	}
	if c.Value() != 15 {
		t.Errorf("Value() = %d, ожидалось 15", c.Value())
	}
	if got := fmt.Sprint(c); got != "visits=15" {
		t.Errorf("fmt.Sprint(c) = %q, ожидалось %q", got, "visits=15")
	}
	c.Reset()
	if c.Value() != 0 {
		t.Errorf("после Reset Value() = %d, ожидалось 0", c.Value())
	}
}

func TestMustNew(t *testing.T) {
	if c := MustNew("ok", 1); c == nil || c.Name() != "ok" {
		t.Errorf("MustNew(ok, 1) = %v", c)
	}
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("MustNew с пустым именем должен паниковать")
		}
		err, ok := r.(error)
		if !ok || !errors.Is(err, ErrEmptyName) {
			t.Errorf("паника со значением %v, ожидалась ошибка ErrEmptyName", r)
		}
	}()
	MustNew("", 1)
}

func TestDefault(t *testing.T) {
	start := Value()
	if Inc() != start+1 || Inc() != start+2 {
		t.Errorf("пакетный Inc() должен увеличивать счётчик по умолчанию на 1")
	}
	if Value() != start+2 {
		t.Errorf("Value() = %d, ожидалось %d", Value(), start+2)
	}
}
