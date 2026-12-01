// Упражнение 20.3 — Выравнивание полей структуры
//
// Каждое поле в памяти выравнивается по своему размеру (int64 — по 8 байтам,
// int32 — по 4, bool — по 1), а размер всей структуры округляется до
// выравнивания самого «строгого» поля. Между полями компилятор вставляет
// невидимые байты-заполнители (padding). Go НЕ переставляет поля сам —
// порядок, в котором ты их объявил, и есть порядок в памяти.
//
// Задание 1. Структуры EventBad и PacketBad объявлены неудачно. Ниже
// заготовлены Event и Packet с ТЕМИ ЖЕ полями (имена и типы менять нельзя) —
// переставь в них поля так, чтобы на 64-битной платформе:
//
//	unsafe.Sizeof(Event{})  == 24   (у EventBad — 40)
//	unsafe.Sizeof(Packet{}) == 16   (у PacketBad — 24)
//
// Задание 2. Реализуй PaddingBytes(v) — сколько байт заполнителя в структуре
// верхнего уровня: размер структуры минус сумма размеров её полей. Для
// значений, которые не являются структурами, верни 0.
//
// Подсказка: простое правило — располагай поля по убыванию размера.
// Подсказка: reflect.TypeOf(v).Kind() == reflect.Struct, t.Size(),
// t.NumField(), t.Field(i).Type.Size().
// Подсказка: линтер fieldalignment (golang.org/x/tools/...) находит такие
// структуры автоматически.
package layout

// EventBad — неудачный порядок полей. НЕ МЕНЯЙ.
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

// Event — те же поля, что у EventBad.
// TODO: переставь поля
type Event struct {
	Active bool
	ID     int64
	Seq    int32
	Flag   bool
	Time   int64
	Kind   uint16
}

// Packet — те же поля, что у PacketBad.
// TODO: переставь поля
type Packet struct {
	Checksum uint64
	Valid    bool
	Length   uint32
	Retry    bool
	Proto    uint8
}

// PaddingBytes возвращает число байт заполнителя в структуре v.
func PaddingBytes(v any) uintptr {
	// TODO: реализуй
	return 0
}
