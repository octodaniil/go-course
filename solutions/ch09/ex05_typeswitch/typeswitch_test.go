package typeswitch

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

type celsius float64

func (c celsius) String() string { return "тепло" }

type both struct{}

func (both) Error() string  { return "я ошибка" }
func (both) String() string { return "я строка" }

type money struct{ cents int64 }

func (m money) Float() float64 { return float64(m.cents) / 100 }

func TestDescribe(t *testing.T) {
	var nilPtr *int
	tests := []struct {
		name string
		v    any
		want string
	}{
		{"nil", nil, "nil"},
		{"int", 42, "int: 42"},
		{"string", "hi", `string: "hi" (len 2)`},
		{"кириллица: длина в байтах", "мир", `string: "мир" (len 6)`},
		{"bool", true, "bool: true"},
		{"[]int", []int{1, 2, 3}, "[]int with 3 elements"},
		{"nil []int", []int(nil), "[]int with 0 elements"},
		{"error", errors.New("boom"), "error: boom"},
		{"stringer", celsius(36.6), "stringer: тепло"},
		{"stringer из stdlib", 2 * time.Second, "stringer: 2s"},
		{"error важнее stringer", both{}, "error: я ошибка"},
		{"int8", int8(-5), "other int: -5"},
		{"int64", int64(1 << 40), "other int: 1099511627776"},
		{"float64", 3.14, "unknown: float64"},
		{"nil-указатель — это не nil-интерфейс", nilPtr, "unknown: *int"},
		{"map", map[string]int{}, "unknown: map[string]int"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.v); got != tt.want {
				t.Errorf("Describe(%#v) = %q, ожидалось %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestToFloat(t *testing.T) {
	tests := []struct {
		name string
		v    any
		want float64
		ok   bool
	}{
		{"int", 7, 7, true},
		{"int8", int8(-8), -8, true},
		{"int32", int32(32), 32, true},
		{"int64", int64(-64), -64, true},
		{"uint", uint(3), 3, true},
		{"uint8", uint8(255), 255, true},
		{"uint64", uint64(1 << 50), 1 << 50, true},
		{"float32", float32(0.5), 0.5, true},
		{"float64", 2.25, 2.25, true},
		{"Floater", money{cents: 1999}, 19.99, true},
		{"строка", "12", 0, false},
		{"nil", nil, 0, false},
		{"bool", true, 0, false},
		{"celsius — не float64 (свой тип)", celsius(1), 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ToFloat(tt.v)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ToFloat(%#v) = (%v, %v), ожидалось (%v, %v)", tt.v, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestSum(t *testing.T) {
	sum, skipped := Sum(1, "два", 3.5, nil, uint8(2), money{cents: 50}, []int{1})
	if sum != 7 {
		t.Errorf("Sum: сумма = %v, ожидалось 7", sum)
	}
	if want := []int{1, 3, 6}; !reflect.DeepEqual(skipped, want) {
		t.Errorf("Sum: пропущены %v, ожидалось %v", skipped, want)
	}
	sum, skipped = Sum()
	if sum != 0 || len(skipped) != 0 {
		t.Errorf("Sum() = (%v, %v), ожидалось (0, [])", sum, skipped)
	}
}
