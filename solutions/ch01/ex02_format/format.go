// Упражнение 1.2 — Форматированный вывод
//
// Эталонное решение.
package format

import "fmt"

// Person описывает человека одной строкой.
func Person(name string, age int, height float64) string {
	// %q сам ставит кавычки и экранирует спецсимволы внутри строки,
	// %.2f округляет до двух знаков после точки.
	return fmt.Sprintf("Имя: %q, возраст: %d, рост: %.2f м", name, age, height)
}

// Percent возвращает долю part от total в процентах с одним знаком после точки.
func Percent(part, total int) string {
	if total == 0 {
		// Защищаемся от деления на ноль: для float оно дало бы NaN или Inf.
		return "0.0%"
	}
	// Преобразуем к float64 ДО деления, иначе 1/4 в целых числах даст 0.
	p := float64(part) / float64(total) * 100
	// Знак процента в формате экранируется удвоением: %%.
	return fmt.Sprintf("%.1f%%", p)
}
