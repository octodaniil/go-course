package multierror

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestFieldErrorText(t *testing.T) {
	var err error = &FieldError{Field: "age", Reason: "must be adult"}
	if got, want := err.Error(), "age: must be adult"; got != want {
		t.Errorf("Error() = %q, ожидалось %q", got, want)
	}
}

func TestValidateAll(t *testing.T) {
	tests := []struct {
		name    string
		f       Form
		fields  []string
		message string
	}{
		{"всё хорошо", Form{"gopher", "s3cretPass", "g@go.dev", 20}, nil, ""},
		{"всё плохо", Form{"go", "123", "nope", 10}, []string{"login", "password", "email", "age"},
			"login: too short\npassword: too short\nemail: invalid\nage: must be adult"},
		{"пароль содержит логин", Form{"admin", "myADMINpass", "a@b", 30}, []string{"password"},
			"password: contains login"},
		{"только возраст", Form{"gopher", "s3cretPass", "g@go.dev", 17}, []string{"age"},
			"age: must be adult"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAll(tt.f)
			if tt.fields == nil {
				if err != nil {
					t.Errorf("ValidateAll(%+v) = %v, ожидалось nil", tt.f, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateAll(%+v) = nil, ожидались ошибки полей %v", tt.f, tt.fields)
			}
			if err.Error() != tt.message {
				t.Errorf("текст ошибки:\n%s\nожидалось:\n%s", err, tt.message)
			}
			if got := Fields(err); !reflect.DeepEqual(got, tt.fields) {
				t.Errorf("Fields = %v, ожидалось %v", got, tt.fields)
			}
			// errors.As находит первую *FieldError в объединённой ошибке.
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Field != tt.fields[0] {
				t.Errorf("errors.As должен найти первую ошибку поля %q", tt.fields[0])
			}
		})
	}
}

func TestFields(t *testing.T) {
	sentinel := errors.New("db down")
	nested := fmt.Errorf("outer: %w", errors.Join(
		&FieldError{"a", "x"},
		fmt.Errorf("mid: %w", &FieldError{"b", "y"}),
		sentinel,
		errors.Join(&FieldError{"c", "z"}),
	))
	tests := []struct {
		name string
		err  error
		want []string
	}{
		{"nil", nil, nil},
		{"обычная ошибка", sentinel, nil},
		{"одна", &FieldError{"login", "x"}, []string{"login"}},
		{"обёрнутая", fmt.Errorf("ctx: %w", &FieldError{"email", "x"}), []string{"email"}},
		{"вложенное дерево", nested, []string{"a", "b", "c"}},
		{"несколько %w", fmt.Errorf("%w; %w", &FieldError{"p", ""}, &FieldError{"q", ""}), []string{"p", "q"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Fields(tt.err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Fields(%v) = %#v, ожидалось %#v", tt.err, got, tt.want)
			}
		})
	}
}

func TestSubmit(t *testing.T) {
	if err := Submit(Form{"gopher", "s3cretPass", "g@go.dev", 20}); err != nil {
		t.Errorf("Submit(корректная) = %v, ожидалось nil", err)
	}
	err := Submit(Form{"bob", "12345678", "bob", 20})
	if err == nil {
		t.Fatal("Submit: ожидалась ошибка")
	}
	if want := "submit bob: email: invalid"; err.Error() != want {
		t.Errorf("Submit: текст %q, ожидалось %q", err.Error(), want)
	}
	if got := Fields(err); !reflect.DeepEqual(got, []string{"email"}) {
		t.Errorf("Fields(Submit(...)) = %v, ожидалось [email]", got)
	}
}
