// Упражнение 20.3 — Выравнивание полей структуры (решение)
package layout

import "reflect"

// EventBad — неудачный порядок полей. НЕ МЕНЯЙ.
//
//	offset 0  Active  bool    + 7 байт padding (ID требует выравнивания 8)
//	offset 8  ID      int64
//	offset 16 Seq     int32
//	offset 20 Flag    bool    + 3 байта padding
//	offset 24 Time    int64
//	offset 32 Kind    uint16  + 6 байт padding (размер кратен 8)
//	итого 40 байт, из них 16 — заполнитель
type EventBad struct {
	Active bool
	ID     int64
	Seq    int32
	Flag   bool
	Time   int64
	Kind   uint16
}

// PacketBad — неудачный порядок полей. НЕ МЕНЯЙ.
type PacketBad struct {
	Checksum uint64
	Valid    bool
	Length   uint32
	Retry    bool
	Proto    uint8
}

// Event — поля по убыванию размера: 8+8+4+2+1+1 = 24, заполнителя нет.
type Event struct {
	ID     int64
	Time   int64
	Seq    int32
	Kind   uint16
	Active bool
	Flag   bool
}

// Packet — 8+4+1+1+1 = 15 байт данных + 1 байт хвостового padding = 16.
type Packet struct {
	Checksum uint64
	Length   uint32
	Valid    bool
	Retry    bool
	Proto    uint8
}

// PaddingBytes возвращает число байт заполнителя в структуре v
// (только верхнего уровня: padding внутри вложенных структур входит
// в размер поля и здесь не учитывается).
func PaddingBytes(v any) uintptr {
	t := reflect.TypeOf(v)
	if t == nil || t.Kind() != reflect.Struct {
		return 0
	}
	var fields uintptr
	for i := range t.NumField() {
		fields += t.Field(i).Type.Size()
	}
	return t.Size() - fields
}
