package validate

import (
	"errors"
	"slices"
	"testing"
)

type Address struct {
	City string `validate:"required"`
	Zip  string `validate:"min=6,max=6"`
}

type Age int

type User struct {
	Name    string   `validate:"required,min=2,max=10"`
	Age     Age      `validate:"min=18,max=150"`
	Tags    []string `validate:"max=3"`
	Email   string   // без тега — не проверяется
	Address Address
	secret  string `validate:"required"` // неэкспортируемое — пропускается
	Score   uint8  `validate:"min=1"`
}

// fieldErrors раскладывает результат Validate в список строк "Поле: правило".
func fieldErrors(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var list []error
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		list = j.Unwrap()
	} else {
		list = []error{err}
	}
	var res []string
	for _, e := range list {
		var fe *FieldError
		if !errors.As(e, &fe) {
			t.Fatalf("Validate вернула ошибку %v (%T), ожидались только *FieldError", e, e)
		}
		res = append(res, fe.Error())
	}
	return res
}

func valid() User {
	return User{Name: "Аня", Age: 30, Tags: []string{"go"}, Address: Address{City: "Казань", Zip: "420000"}, Score: 5}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		modify func(u *User)
		want   []string
	}{
		{"корректный пользователь", func(u *User) {}, nil},
		{"пустое имя — required", func(u *User) { u.Name = "" }, []string{"Name: required"}},
		{"короткое имя — min", func(u *User) { u.Name = "Я" }, []string{"Name: min=2"}},
		{"длина в рунах, а не в байтах", func(u *User) { u.Name = "Александра" }, nil},
		{"длинное имя — max", func(u *User) { u.Name = "Константинопольский" }, []string{"Name: max=10"}},
		{"именованный int — min", func(u *User) { u.Age = 17 }, []string{"Age: min=18"}},
		{"max для среза", func(u *User) { u.Tags = []string{"a", "b", "c", "d"} }, []string{"Tags: max=3"}},
		{"uint8 — min", func(u *User) { u.Score = 0 }, []string{"Score: min=1"}},
		{"вложенная структура", func(u *User) { u.Address.City = "" }, []string{"Address.City: required"}},
		{"несколько нарушений по порядку полей", func(u *User) {
			u.Name, u.Age, u.Address.Zip = "", 200, "123"
		}, []string{"Name: required", "Age: max=150", "Address.Zip: min=6"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := valid()
			tt.modify(&u)
			got := fieldErrors(t, Validate(u))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Validate(%+v) = %q, ожидалось %q", u, got, tt.want)
			}
			// Указатель на структуру проверяется так же.
			if gotPtr := fieldErrors(t, Validate(&u)); !slices.Equal(gotPtr, tt.want) {
				t.Errorf("Validate(&u) = %q, ожидалось %q", gotPtr, tt.want)
			}
		})
	}
}

func TestValidateNotStruct(t *testing.T) {
	var nilUser *User
	for _, v := range []any{42, "строка", nil, nilUser, []User{}} {
		if err := Validate(v); !errors.Is(err, ErrNotStruct) {
			t.Errorf("Validate(%#v) = %v, ожидалась ErrNotStruct", v, err)
		}
	}
}

func TestValidateBadTag(t *testing.T) {
	tests := []struct {
		name string
		v    any
	}{
		{"неизвестное правило", struct {
			X string `validate:"email"`
		}{}},
		{"не число", struct {
			X string `validate:"min=abc"`
		}{}},
		{"min без аргумента", struct {
			X int `validate:"min"`
		}{}},
		{"min к bool", struct {
			X bool `validate:"min=1"`
		}{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(tt.v); !errors.Is(err, ErrBadTag) {
				t.Errorf("Validate(%+v) = %v, ожидалась ошибка, оборачивающая ErrBadTag", tt.v, err)
			}
		})
	}
}
