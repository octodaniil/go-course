// Упражнение 3.2 — switch во всех видах
//
// Эталонное решение.
package grade

// Grade переводит баллы 0..100 в оценку. Для неверных баллов — "".
func Grade(score int) string {
	// Switch без условия эквивалентен switch true: выполняется первый case,
	// чьё выражение истинно. Поэтому достаточно проверять только нижнюю
	// границу — верхнюю уже «отсекли» предыдущие case.
	switch {
	case score < 0 || score > 100:
		return ""
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

// Season возвращает время года по номеру месяца 1..12.
func Season(month int) string {
	// В одном case можно перечислить несколько значений через запятую —
	// fallthrough для этого не нужен.
	switch month {
	case 12, 1, 2:
		return "зима"
	case 3, 4, 5:
		return "весна"
	case 6, 7, 8:
		return "лето"
	case 9, 10, 11:
		return "осень"
	}
	return ""
}

// isLeap сообщает, високосный ли год по григорианскому календарю.
func isLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// DaysInMonth возвращает число дней в месяце. Для неверного месяца — 0.
func DaysInMonth(month, year int) int {
	switch month {
	case 2:
		if isLeap(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	default:
		return 0
	}
}
