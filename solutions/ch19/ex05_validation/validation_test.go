package validation

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatorEmpty(t *testing.T) {
	v := New()
	if v == nil {
		t.Fatal("New вернула nil")
	}
	if !v.Valid() {
		t.Error("новый валидатор должен быть Valid()")
	}
	if err := v.Err(); err != nil {
		t.Errorf("Err() без ошибок = %v, ожидалось nil (именно nil-интерфейс!)", err)
	}
}

func TestValidatorRules(t *testing.T) {
	tests := []struct {
		name      string
		apply     func(v *Validator)
		wantField string // "" — ошибок быть не должно
	}{
		{"required ok", func(v *Validator) { v.Required("name", "Аня") }, ""},
		{"required пусто", func(v *Validator) { v.Required("name", "") }, "name"},
		{"required пробелы", func(v *Validator) { v.Required("name", "   ") }, "name"},
		{"minlen ok (руны)", func(v *Validator) { v.MinLen("pass", "пароль", 6) }, ""},
		{"minlen мало", func(v *Validator) { v.MinLen("pass", "abc", 6) }, "pass"},
		{"maxlen ok (руны)", func(v *Validator) { v.MaxLen("nick", "ёжик", 4) }, ""},
		{"maxlen много", func(v *Validator) { v.MaxLen("nick", "abcde", 4) }, "nick"},
		{"email ok", func(v *Validator) { v.Email("email", "a@b.io") }, ""},
		{"email без @", func(v *Validator) { v.Email("email", "ab.io") }, "email"},
		{"email без точки в домене", func(v *Validator) { v.Email("email", "a@localhost") }, "email"},
		{"email пробел", func(v *Validator) { v.Email("email", "a b@c.io") }, "email"},
		{"range ok", func(v *Validator) { v.Range("age", 18, 18, 120) }, ""},
		{"range мало", func(v *Validator) { v.Range("age", 17, 18, 120) }, "age"},
		{"range много", func(v *Validator) { v.Range("age", 121, 18, 120) }, "age"},
		{"oneof ok", func(v *Validator) { v.OneOf("role", "admin", "user", "admin") }, ""},
		{"oneof нет", func(v *Validator) { v.OneOf("role", "root", "user", "admin") }, "role"},
		{"check true", func(v *Validator) { v.Check(true, "terms", "нужно согласие") }, ""},
		{"check false", func(v *Validator) { v.Check(false, "terms", "нужно согласие") }, "terms"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			if v == nil {
				t.Fatal("New вернула nil")
			}
			tt.apply(v)
			err := v.Err()
			if tt.wantField == "" {
				if err != nil {
					t.Errorf("ожидалось отсутствие ошибок, получено %v", err)
				}
				return
			}
			var ve ValidationErrors
			if !errors.As(err, &ve) {
				t.Fatalf("Err() = %v, ожидалась ValidationErrors", err)
			}
			if len(ve) != 1 || ve[0].Field != tt.wantField || ve[0].Message == "" {
				t.Errorf("ожидалась одна ошибка по полю %q с непустым сообщением, получено %#v", tt.wantField, ve)
			}
		})
	}
}

func TestOneErrorPerField(t *testing.T) {
	v := New()
	if v == nil {
		t.Fatal("New вернула nil")
	}
	// Пустое поле не прошло Required — следующие правила для него не добавляют ошибок.
	v.Required("name", "")
	v.MinLen("name", "", 2)
	v.Required("email", "")
	v.Email("email", "")
	var ve ValidationErrors
	if !errors.As(v.Err(), &ve) {
		t.Fatalf("Err() = %v, ожидалась ValidationErrors", v.Err())
	}
	if len(ve) != 2 || ve[0].Field != "name" || ve[1].Field != "email" {
		t.Errorf("ожидалось по одной ошибке на поле в порядке добавления (name, email), получено %#v", ve)
	}
}

func TestValidationErrorsMessage(t *testing.T) {
	ve := ValidationErrors{
		{Field: "name", Message: "обязательное поле"},
		{Field: "age", Message: "должно быть от 18 до 120"},
	}
	want := "name: обязательное поле; age: должно быть от 18 до 120"
	if got := ve.Error(); got != want {
		t.Errorf("Error() = %q, ожидалось %q", got, want)
	}
	if got := ve.Fields(); len(got) != 2 || got["name"] != "обязательное поле" {
		t.Errorf("Fields() = %v, ожидалась карта поле→сообщение", got)
	}
}

func TestValidateSignup(t *testing.T) {
	good := SignupRequest{Name: "Аня", Email: "anya@example.com", Password: "secret123", Age: 30, Role: "user", AcceptTerms: true}
	if err := ValidateSignup(good); err != nil {
		t.Fatalf("ValidateSignup(корректный запрос) = %v, ожидалось nil", err)
	}

	tests := []struct {
		name   string
		mutate func(r *SignupRequest)
		fields []string
	}{
		{"пустое имя", func(r *SignupRequest) { r.Name = "" }, []string{"name"}},
		{"длинное имя", func(r *SignupRequest) { r.Name = strings.Repeat("я", 51) }, []string{"name"}},
		{"плохой email", func(r *SignupRequest) { r.Email = "nope" }, []string{"email"}},
		{"короткий пароль", func(r *SignupRequest) { r.Password = "123" }, []string{"password"}},
		{"ребёнок", func(r *SignupRequest) { r.Age = 12 }, []string{"age"}},
		{"роль", func(r *SignupRequest) { r.Role = "root" }, []string{"role"}},
		{"без согласия", func(r *SignupRequest) { r.AcceptTerms = false }, []string{"accept_terms"}},
		{"всё плохо", func(r *SignupRequest) { *r = SignupRequest{} },
			[]string{"name", "email", "password", "age", "role", "accept_terms"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := good
			tt.mutate(&r)
			var ve ValidationErrors
			if !errors.As(ValidateSignup(r), &ve) {
				t.Fatalf("ValidateSignup(%+v) должна вернуть ValidationErrors", r)
			}
			if len(ve) != len(tt.fields) {
				t.Fatalf("ожидались ошибки по полям %v, получено %#v", tt.fields, ve)
			}
			for i, f := range tt.fields {
				if ve[i].Field != f {
					t.Errorf("ошибка #%d по полю %q, ожидалось %q", i, ve[i].Field, f)
				}
			}
		})
	}
}
