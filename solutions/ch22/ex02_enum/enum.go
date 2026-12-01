// Упражнение 22.2 — String() для перечисления в стиле stringer (решение)
package enum

import (
	"errors"
	"fmt"
	"strconv"
)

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

// Приём stringer: все имена в одной строке, границы — в массиве смещений.
// String() возвращает подстроку — без аллокаций и без map.
const weekdayNames = "MondayTuesdayWednesdayThursdayFridaySaturdaySunday"

var weekdayIndex = [...]uint8{0, 6, 13, 22, 30, 36, 44, 50}

// Проверка на этапе компиляции, как в коде stringer: если значения констант
// изменятся, индекс выйдет за границы массива из одного элемента.
func _() {
	var x [1]struct{}
	_ = x[Monday-0]
	_ = x[Sunday-6]
}

func (d Weekday) String() string {
	if d < 0 || int(d) >= len(weekdayIndex)-1 {
		// Не паникуем и не возвращаем "": значение вне диапазона видно в логах.
		return "Weekday(" + strconv.Itoa(int(d)) + ")"
	}
	return weekdayNames[weekdayIndex[d]:weekdayIndex[d+1]]
}

// ParseWeekday — обратное преобразование: имя → значение.
func ParseWeekday(s string) (Weekday, error) {
	// Линейный поиск по 7 элементам быстрее и проще map.
	for d := Monday; d <= Sunday; d++ {
		if d.String() == s {
			return d, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownWeekday, s)
}

// MarshalText реализует encoding.TextMarshaler: encoding/json, encoding/xml
// и флаги используют его, чтобы писать "Monday" вместо 0.
func (d Weekday) MarshalText() ([]byte, error) {
	if d < Monday || d > Sunday {
		return nil, fmt.Errorf("%w: %d", ErrUnknownWeekday, int(d))
	}
	return []byte(d.String()), nil
}

// UnmarshalText реализует encoding.TextUnmarshaler. Получатель — указатель:
// метод меняет значение.
func (d *Weekday) UnmarshalText(text []byte) error {
	v, err := ParseWeekday(string(text))
	if err != nil {
		return err
	}
	*d = v
	return nil
}
