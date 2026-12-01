package layout

import (
	"reflect"
	"sort"
	"testing"
	"unsafe"
)

// fieldSet возвращает отсортированный список "имя:тип" всех полей структуры.
func fieldSet(t reflect.Type) []string {
	var res []string
	for i := range t.NumField() {
		f := t.Field(i)
		res = append(res, f.Name+":"+f.Type.String())
	}
	sort.Strings(res)
	return res
}

func requires64bit(t *testing.T) {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("ожидаемые размеры рассчитаны для 64-битной платформы")
	}
}

func TestSameFields(t *testing.T) {
	pairs := []struct {
		name      string
		bad, good reflect.Type
	}{
		{"Event", reflect.TypeOf(EventBad{}), reflect.TypeOf(Event{})},
		{"Packet", reflect.TypeOf(PacketBad{}), reflect.TypeOf(Packet{})},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			if !reflect.DeepEqual(fieldSet(p.bad), fieldSet(p.good)) {
				t.Errorf("набор полей %s должен совпадать с исходным: %v vs %v",
					p.name, fieldSet(p.good), fieldSet(p.bad))
			}
		})
	}
}

func TestSizes(t *testing.T) {
	requires64bit(t)
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Event", unsafe.Sizeof(Event{}), 24},
		{"Packet", unsafe.Sizeof(Packet{}), 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("unsafe.Sizeof(%s{}) = %d, ожидалось %d — переставь поля", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestPaddingBytes(t *testing.T) {
	requires64bit(t)
	tests := []struct {
		name string
		v    any
		want uintptr
	}{
		{"EventBad", EventBad{}, 16},
		{"Event", Event{}, 0},
		{"PacketBad", PacketBad{}, 9},
		{"Packet", Packet{}, 1},
		{"struct{}", struct{}{}, 0},
		{"int64", int64(0), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PaddingBytes(tt.v); got != tt.want {
				t.Errorf("PaddingBytes(%s) = %d, ожидалось %d", tt.name, got, tt.want)
			}
		})
	}
}
