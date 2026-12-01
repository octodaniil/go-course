package sentinel

import (
	"errors"
	"testing"
)

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

func TestGetSet(t *testing.T) {
	s := NewStore()
	if s == nil {
		t.Fatal("NewStore() вернул nil")
	}
	if err := s.Set("lang", "go"); err != nil {
		t.Fatalf("Set: неожиданная ошибка %v", err)
	}
	v, err := s.Get("lang")
	if v != "go" || err != nil {
		t.Errorf(`Get("lang") = (%q, %v), ожидалось ("go", nil)`, v, err)
	}

	tests := []struct {
		name    string
		key     string
		wantErr error
		wantMsg string
	}{
		{"нет ключа", "missing", ErrNotFound, `get "missing": not found`},
		{"пустой ключ", "", ErrEmptyKey, "empty key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Get(tt.key)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Get(%q): errors.Is(%v, %v) = false", tt.key, err, tt.wantErr)
			}
			if errText(err) != tt.wantMsg {
				t.Errorf("Get(%q): текст ошибки %q, ожидалось %q", tt.key, errText(err), tt.wantMsg)
			}
		})
	}
	if err := s.Set("", "x"); !errors.Is(err, ErrEmptyKey) {
		t.Errorf(`Set("", "x") = %v, ожидалось ErrEmptyKey`, err)
	}
}

func TestDelete(t *testing.T) {
	s := NewStore()
	s.Set("a", "1")
	if err := s.Delete("a"); err != nil {
		t.Errorf(`Delete("a") = %v, ожидалось nil`, err)
	}
	if _, err := s.Get("a"); !errors.Is(err, ErrNotFound) {
		t.Errorf("после Delete ключ должен пропасть, Get вернул %v", err)
	}
	err := s.Delete("a")
	if !errors.Is(err, ErrNotFound) || errText(err) != `delete "a": not found` {
		t.Errorf(`повторный Delete("a") = %q, ожидалось "delete \"a\": not found"`, errText(err))
	}
	if err := s.Delete(""); !errors.Is(err, ErrEmptyKey) {
		t.Errorf(`Delete("") = %v, ожидалось ErrEmptyKey`, err)
	}
}

func TestFreeze(t *testing.T) {
	s := NewStore()
	s.Set("k", "v")
	s.Freeze()
	err := s.Set("k", "new")
	if !errors.Is(err, ErrReadOnly) || errText(err) != `set "k": store is read-only` {
		t.Errorf(`Set после Freeze = %q, ожидалось "set \"k\": store is read-only"`, errText(err))
	}
	if err := s.Delete("k"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Delete после Freeze = %v, ожидалось ErrReadOnly", err)
	}
	if v, err := s.Get("k"); v != "v" || err != nil {
		t.Errorf(`Get после Freeze = (%q, %v), ожидалось ("v", nil)`, v, err)
	}
}

func TestGetOr(t *testing.T) {
	s := NewStore()
	s.Set("port", "8080")
	tests := []struct {
		key, def string
		want     string
		wantErr  error
	}{
		{"port", "80", "8080", nil},
		{"host", "localhost", "localhost", nil},
		{"", "x", "", ErrEmptyKey},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got, err := s.GetOr(tt.key, tt.def)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("GetOr(%q, %q) = (%q, %v), ожидалось (%q, %v)", tt.key, tt.def, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
