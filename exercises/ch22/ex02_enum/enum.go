// Упражнение 22.2 — String() для перечисления в стиле stringer
//
// Утилита stringer генерирует для перечислений метод String() особого вида:
// все имена склеены в ОДНУ строку, а массив хранит смещения границ:
//
//	const _Color_name = "RedGreenBlue"
//	var _Color_index = [...]uint8{0, 3, 8, 12}
//	// String(): return _Color_name[_Color_index[i]:_Color_index[i+1]]
//
// Подстрока не копирует данные, поэтому String() не делает ни одной
// аллокации, а значение вне диапазона печатается как "Color(42)".
//
// Реализуй для Weekday вручную, в том же стиле:
//
//   - String(): "Monday" ... "Sunday"; вне диапазона — "Weekday(7)",
//     "Weekday(-1)". Для допустимых значений — 0 аллокаций (тест проверяет).
//   - ParseWeekday(s): точное (с учётом регистра) имя → значение; иначе
//     ошибка, оборачивающая ErrUnknownWeekday.
//   - MarshalText / UnmarshalText (интерфейсы encoding.TextMarshaler и
//     encoding.TextUnmarshaler): тогда encoding/json сам пишет "Friday"
//     вместо 4 и читает обратно. MarshalText для значения вне диапазона и
//     UnmarshalText для неизвестного имени возвращают ошибку с
//     ErrUnknownWeekday.
//
// Подсказка: посчитай смещения: Monday(6) Tuesday(7) Wednesday(9)...
// Подсказка: добавь функцию func _() { var x [1]struct{}; _ = x[Monday-0] ... }
// — как stringer: она не даст молча устареть таблице имён.
// Подсказка: у UnmarshalText получатель — указатель (*Weekday).
package enum

import "errors"

// Weekday — день недели.
type Weekday int

const (
	Monday Weekday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// ErrUnknownWeekday — ParseWeekday/UnmarshalText получили неизвестное имя.
var ErrUnknownWeekday = errors.New("неизвестный день недели")

func (d Weekday) String() string {
	// TODO: реализуй
	return ""
}

// ParseWeekday — обратное преобразование: имя → значение.
func ParseWeekday(s string) (Weekday, error) {
	// TODO: реализуй
	_ = s
	return 0, nil
}

// MarshalText реализует encoding.TextMarshaler.
func (d Weekday) MarshalText() ([]byte, error) {
	// TODO: реализуй
	return nil, nil
}

// UnmarshalText реализует encoding.TextUnmarshaler.
func (d *Weekday) UnmarshalText(text []byte) error {
	// TODO: реализуй
	_ = text
	return nil
}
