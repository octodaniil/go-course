package ptrconstraint

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Level — уровень логирования, заполняется из строки через (*Level).Set.
type Level int

func (l *Level) Set(s string) error {
	switch strings.ToLower(s) {
	case "debug":
		*l = 0
	case "info":
		*l = 1
	case "error":
		*l = 2
	default:
		return fmt.Errorf("unknown level %q", s)
	}
	return nil
}

// Port — номер порта с проверкой диапазона.
type Port uint16

func (p *Port) Set(s string) error {
	n, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("port must be positive")
	}
	*p = Port(n)
	return nil
}

func TestParseAllLevels(t *testing.T) {
	got, err := ParseAll[Level]([]string{"info", "DEBUG", "error"})
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if want := []Level{1, 0, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("ParseAll[Level] = %v, ожидалось %v", got, want)
	}
}

func TestParseAllPorts(t *testing.T) {
	got, err := ParseAll[Port]([]string{"80", "8080"})
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if want := []Port{80, 8080}; !reflect.DeepEqual(got, want) {
		t.Errorf("ParseAll[Port] = %v, ожидалось %v", got, want)
	}
}

func TestParseAllEmpty(t *testing.T) {
	got, err := ParseAll[Port](nil)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("ParseAll(nil) = %v, ожидался пустой срез", got)
	}
}

func TestParseAllError(t *testing.T) {
	tests := []struct {
		name    string
		items   []string
		wantMsg string
	}{
		{"второй элемент", []string{"80", "0"}, "item 1: port must be positive"},
		{"первый элемент", []string{"abc"}, `item 0: strconv.ParseUint: parsing "abc": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAll[Port](tt.items)
			if err == nil {
				t.Fatalf("ParseAll(%q) вернул nil-ошибку, ожидалась %q", tt.items, tt.wantMsg)
			}
			if err.Error() != tt.wantMsg {
				t.Errorf("текст ошибки %q, ожидалось %q", err.Error(), tt.wantMsg)
			}
			if got != nil {
				t.Errorf("при ошибке результат должен быть nil, получено %v", got)
			}
		})
	}
}

func TestParseAllWrapsError(t *testing.T) {
	_, err := ParseAll[Level]([]string{"loud"})
	if err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if errors.Unwrap(err) == nil {
		t.Errorf("ошибка %q должна оборачивать исходную через %%w", err)
	}
}

// IDs — именованный тип среза: Filter должен вернуть IDs, а не []int.
type IDs []int

func TestFilterKeepsNamedType(t *testing.T) {
	var got IDs = Filter(IDs{1, 2, 3, 4, 5, 6}, func(v int) bool { return v%2 == 0 })
	if want := (IDs{2, 4, 6}); !reflect.DeepEqual(got, want) {
		t.Errorf("Filter = %v, ожидалось %v", got, want)
	}
}

func TestFilterDoesNotModifyInput(t *testing.T) {
	in := []string{"a", "bb", "ccc"}
	got := Filter(in, func(s string) bool { return len(s) > 1 })
	if want := []string{"bb", "ccc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Filter = %v, ожидалось %v", got, want)
	}
	if want := []string{"a", "bb", "ccc"}; !reflect.DeepEqual(in, want) {
		t.Errorf("Filter изменил исходный срез: %v", in)
	}
}

func TestFirstNonZero(t *testing.T) {
	if got, ok := FirstNonZero("", "", "go", "x"); !ok || got != "go" {
		t.Errorf(`FirstNonZero("", "", "go", "x") = (%q, %v), ожидалось ("go", true)`, got, ok)
	}
	if got, ok := FirstNonZero(0, 0, 7); !ok || got != 7 {
		t.Errorf("FirstNonZero(0, 0, 7) = (%v, %v), ожидалось (7, true)", got, ok)
	}
	if got, ok := FirstNonZero(0, 0); ok || got != 0 {
		t.Errorf("FirstNonZero(0, 0) = (%v, %v), ожидалось (0, false)", got, ok)
	}
	if got, ok := FirstNonZero[int](); ok || got != 0 {
		t.Errorf("FirstNonZero() = (%v, %v), ожидалось (0, false)", got, ok)
	}
}
