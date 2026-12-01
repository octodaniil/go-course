package validation

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestValidationErrorText(t *testing.T) {
	var err error = &ValidationError{Field: "email", Reason: "must contain @"}
	if got, want := err.Error(), "invalid email: must contain @"; got != want {
		t.Errorf("Error() = %q, ожидалось %q", got, want)
	}
}

func TestValidateUser(t *testing.T) {
	tests := []struct {
		name       string
		u          User
		wantField  string
		wantReason string
	}{
		{"корректный", User{Name: "Анна", Email: "anna@example.com", Age: 30}, "", ""},
		{"граница возраста 0", User{Name: "Бо", Email: "b@x", Age: 0}, "", ""},
		{"граница возраста 150", User{Name: "Бо", Email: "b@x", Age: 150}, "", ""},
		{"пустое имя", User{Name: "", Email: "a@b", Age: 1}, "name", "must not be empty"},
		{"имя из пробелов", User{Name: "   ", Email: "a@b", Age: 1}, "name", "must not be empty"},
		{"длинное имя", User{Name: strings.Repeat("я", 51), Email: "a@b", Age: 1}, "name", "too long"},
		{"50 рун — можно", User{Name: strings.Repeat("я", 50), Email: "a@b", Age: 1}, "", ""},
		{"нет @", User{Name: "Анна", Email: "anna.example.com", Age: 1}, "email", "must contain @"},
		{"отрицательный возраст", User{Name: "Анна", Email: "a@b", Age: -1}, "age", "must be between 0 and 150"},
		{"слишком старый", User{Name: "Анна", Email: "a@b", Age: 151}, "age", "must be between 0 and 150"},
		{"первая ошибка — имя", User{Name: "", Email: "", Age: -5}, "name", "must not be empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUser(tt.u)
			if tt.wantField == "" {
				// Сравнение именно с nil: typed nil (*ValidationError)(nil)
				// внутри интерфейса error здесь не пройдёт.
				if err != nil {
					t.Errorf("ValidateUser(%+v) = %v, ожидалось nil", tt.u, err)
				}
				return
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("ValidateUser(%+v) = %v, ожидалась *ValidationError", tt.u, err)
			}
			if ve.Field != tt.wantField || ve.Reason != tt.wantReason {
				t.Errorf("ValidateUser(%+v): Field=%q Reason=%q, ожидалось Field=%q Reason=%q",
					tt.u, ve.Field, ve.Reason, tt.wantField, tt.wantReason)
			}
		})
	}
}

func TestRegister(t *testing.T) {
	if err := Register(User{Name: "Ок", Email: "ok@ok", Age: 20}); err != nil {
		t.Errorf("Register(корректный) = %v, ожидалось nil", err)
	}
	err := Register(User{Name: "Иван", Email: "ivan", Age: 20})
	if err == nil {
		t.Fatal("Register: ожидалась ошибка")
	}
	if want := `register "Иван": invalid email: must contain @`; err.Error() != want {
		t.Errorf("Register: текст %q, ожидалось %q", err.Error(), want)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "email" {
		t.Errorf("Register: *ValidationError должна находиться через errors.As")
	}
}

func TestFieldOf(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"чужая ошибка", errors.New("boom"), ""},
		{"прямо", &ValidationError{Field: "age"}, "age"},
		{"обёрнута дважды", fmt.Errorf("a: %w", fmt.Errorf("b: %w", &ValidationError{Field: "name"})), "name"},
		{"через Register", Register(User{Name: "Х", Email: "x@x", Age: 999}), "age"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FieldOf(tt.err); got != tt.want {
				t.Errorf("FieldOf(%v) = %q, ожидалось %q", tt.err, got, tt.want)
			}
		})
	}
}
