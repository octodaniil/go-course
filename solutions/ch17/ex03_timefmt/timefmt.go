// Упражнение 17.3 — Форматирование времени и длительностей (решение)
package timefmt

import (
	"strconv"
	"strings"
	"time"
)

// Layout — формат "ДД.ММ.ГГГГ ЧЧ:ММ" в нотации пакета time.
// Каждое число эталона Mon Jan 2 15:04:05 MST 2006 обозначает своё поле:
// 02 — день, 01 — месяц, 2006 — год, 15 — часы (24ч), 04 — минуты.
const Layout = "02.01.2006 15:04"

// FormatRU форматирует время как "ДД.ММ.ГГГГ ЧЧ:ММ".
// Format использует часовой пояс самого t — никаких конвертаций.
func FormatRU(t time.Time) string {
	return t.Format(Layout)
}

// ParseRU разбирает строку "ДД.ММ.ГГГГ ЧЧ:ММ" в часовом поясе loc.
// time.Parse без информации о поясе в строке вернул бы UTC — нам нужен loc.
func ParseRU(s string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(Layout, strings.TrimSpace(s), loc)
}

// Human возвращает длительность в виде "1д 2ч 3м 4с".
func Human(d time.Duration) string {
	// Отбрасываем доли секунды ДО анализа знака: -0.5с превращается в 0.
	d = d.Truncate(time.Second)
	if d == 0 {
		return "0с"
	}
	sign := ""
	if d < 0 {
		sign = "-"
		d = -d // для math.MinInt64 переполнилось бы, но после Truncate до секунд это невозможно
	}

	units := []struct {
		size   time.Duration
		suffix string
	}{
		{24 * time.Hour, "д"},
		{time.Hour, "ч"},
		{time.Minute, "м"},
		{time.Second, "с"},
	}
	parts := make([]string, 0, len(units))
	for _, u := range units {
		n := d / u.size // целочисленное деление int64
		d -= n * u.size
		if n > 0 {
			parts = append(parts, strconv.FormatInt(int64(n), 10)+u.suffix)
		}
	}
	return sign + strings.Join(parts, " ")
}

// Age возвращает число полных лет между birth и now.
//
// Нельзя делить now.Sub(birth) на 365 дней: високосные годы дадут ошибку
// на день-два возле дня рождения. Считаем календарно: разница годов минус
// единица, если день рождения в этом году ещё не наступил.
func Age(birth, now time.Time) int {
	if now.Before(birth) {
		return 0
	}
	years := now.Year() - birth.Year()
	bm, bd := birth.Month(), birth.Day()
	nm, nd := now.Month(), now.Day()
	if nm < bm || (nm == bm && nd < bd) {
		years--
	}
	// 29 февраля → 28 февраля невисокосного: 28 < 29, значит «ещё не наступил»;
	// 1 марта: месяц больше — наступил. Ровно так, как требует условие.
	return years
}
