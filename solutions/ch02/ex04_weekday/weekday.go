// Упражнение 2.4 — Дни недели через iota
//
// Эталонное решение.
package weekday

// Weekday — день недели. Отдельный тип, а не голый int: так сигнатуры
// функций сами себя документируют, и случайно передать «число яблок»
// вместо дня недели не получится.
type Weekday int

// iota в блоке const начинается с 0 и увеличивается на 1 в каждой строке.
// Тип и выражение («= iota») повторяются неявно для следующих строк.
const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// DaysInWeek вычисляется из констант — если дни поменяют, число обновится само.
const DaysInWeek = int(Saturday) + 1

// names — таблица названий. Индекс массива совпадает со значением Weekday.
var names = [DaysInWeek]string{
	"воскресенье", "понедельник", "вторник", "среда",
	"четверг", "пятница", "суббота",
}

// Name возвращает русское название дня.
func Name(d Weekday) string {
	if d < Sunday || d > Saturday {
		return "неизвестно"
	}
	return names[d]
}

// IsWeekend сообщает, выходной ли это.
func IsWeekend(d Weekday) bool {
	return d == Saturday || d == Sunday
}

// Add возвращает день недели, который наступит через n дней (n может быть < 0).
func Add(d Weekday, n int) Weekday {
	// Остаток в Go может быть отрицательным, поэтому нормализуем:
	// (x%m + m) % m всегда лежит в диапазоне [0, m).
	v := (int(d) + n%DaysInWeek + DaysInWeek) % DaysInWeek
	return Weekday(v)
}
