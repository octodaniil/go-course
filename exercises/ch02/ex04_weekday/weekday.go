// Упражнение 2.4 — Дни недели через iota
//
//  1. Перепиши блок констант ниже через iota так, чтобы
//     Sunday == 0, Monday == 1, ..., Saturday == 6 (тип — Weekday).
//     Значение DaysInWeek (нетипизированная константа) должно стать 7 —
//     лучше вычислить его из Saturday, а не писать 7 руками.
//
//  2. Name(d Weekday) string — русское название дня в нижнем регистре:
//     "воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница",
//     "суббота". Для любого другого значения — "неизвестно".
//
// 3. IsWeekend(d Weekday) bool — true для субботы и воскресенья.
//
//  4. Add(d Weekday, n int) Weekday — какой день будет через n дней
//     (n бывает отрицательным и больше 7):
//     - Add(Saturday, 1)  == Sunday
//     - Add(Monday, 100)  == Wednesday
//     - Add(Sunday, -1)   == Saturday
//
// Проверка: go test ./exercises/ch02/ex04_weekday
//
// Подсказка: в блоке const выражение и тип повторяются для следующих строк.
// Подсказка: для Name подойдёт массив [7]string, индексируемый днём
// (не забудь проверить границы!), или цепочка if.
// Подсказка: Add — это арифметика по модулю 7. Помни, что -1 % 7 == -1 в Go.
package weekday

// Weekday — день недели.
type Weekday int

// TODO: перепиши через iota.
const (
	Sunday    Weekday = 0
	Monday    Weekday = 0
	Tuesday   Weekday = 0
	Wednesday Weekday = 0
	Thursday  Weekday = 0
	Friday    Weekday = 0
	Saturday  Weekday = 0
)

// TODO: вычисли из Saturday.
const DaysInWeek = 0

// Name возвращает русское название дня.
func Name(d Weekday) string {
	// TODO: реализуй
	return ""
}

// IsWeekend сообщает, выходной ли это.
func IsWeekend(d Weekday) bool {
	// TODO: реализуй
	return false
}

// Add возвращает день недели, который наступит через n дней.
func Add(d Weekday, n int) Weekday {
	// TODO: реализуй
	return 0
}
