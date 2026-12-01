package typednil

import (
	"errors"
	"testing"
)

func TestAsError(t *testing.T) {
	if err := AsError(nil); err != nil {
		t.Errorf("AsError(nil) = %#v: получился интерфейс с nil-указателем внутри, а не nil", err)
	}
	ce := &CheckError{"x", "y"}
	err := AsError(ce)
	if err == nil {
		t.Fatal("AsError(&CheckError{}) = nil, ожидалась ошибка")
	}
	var got *CheckError
	if !errors.As(err, &got) || got != ce {
		t.Errorf("AsError должен вернуть тот же *CheckError")
	}
	if err.Error() != "x: y" {
		t.Errorf("Error() = %q, ожидалось %q", err.Error(), "x: y")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		login     string
		wantCheck string // "" — ошибки быть не должно
	}{
		{"gopher", ""},
		{"a", ""},
		{"exactly16chars!!", ""},
		{"", "not-empty"},
		{"   ", "not-empty"},
		{"this-login-is-way-too-long", "max-len"},
		{"суслик", "ascii"},
		{"go-суслик-с-очень-длинным-именем", "max-len"},
	}
	for _, tt := range tests {
		t.Run(tt.login, func(t *testing.T) {
			err := Validate(tt.login)
			if tt.wantCheck == "" {
				if err != nil {
					t.Errorf("Validate(%q) = %#v, ожидалось nil (не забыл про typed nil?)", tt.login, err)
				}
				return
			}
			var ce *CheckError
			if !errors.As(err, &ce) || ce == nil {
				t.Fatalf("Validate(%q) = %v, ожидалась *CheckError", tt.login, err)
			}
			if ce.Check != tt.wantCheck {
				t.Errorf("Validate(%q): сработала проверка %q, ожидалось %q", tt.login, ce.Check, tt.wantCheck)
			}
		})
	}
}

func TestFirstFailing(t *testing.T) {
	if err := FirstFailing("abc"); err != nil {
		t.Errorf("FirstFailing без проверок = %#v, ожидалось nil", err)
	}
	if err := FirstFailing("abc", NotEmpty, ASCII); err != nil {
		t.Errorf("FirstFailing(все проходят) = %#v, ожидалось nil", err)
	}
	called := 0
	spy := func(s string) *CheckError { called++; return nil }
	err := FirstFailing("", spy, NotEmpty, spy)
	if err == nil || err.Error() != "not-empty: string is empty" {
		t.Errorf("FirstFailing = %v, ожидалось %q", err, "not-empty: string is empty")
	}
	if called != 1 {
		t.Errorf("после первой ошибки проверки не должны вызываться: spy вызван %d раз, ожидалось 1", called)
	}
}

func TestCountFailed(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"ok", 0},
		{"", 1},
		{"очень-длинная-строка", 2},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			if got := CountFailed(tt.s, NotEmpty, MaxLen(10), ASCII); got != tt.want {
				t.Errorf("CountFailed(%q) = %d, ожидалось %d", tt.s, got, tt.want)
			}
		})
	}
}
