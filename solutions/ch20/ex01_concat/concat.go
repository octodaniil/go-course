// Упражнение 20.1 — Конкатенация без лишних аллокаций (решение)
package concat

import "strings"

const (
	sepComma = ", "
	sepAnd   = " и "
)

// FormatList перечисляет элементы через запятую с «и» перед последним.
func FormatList(items []string) string {
	switch len(items) {
	case 0:
		return "" // пустая строка — литерал, аллокаций нет
	case 1:
		return items[0] // строки неизменяемы — копировать незачем
	}

	// Проход 1: точная длина результата.
	n := len(sepAnd) + len(sepComma)*(len(items)-2)
	for _, s := range items {
		n += len(s)
	}

	// Проход 2: одна аллокация на Grow, дальше только копирование.
	var b strings.Builder
	b.Grow(n)
	last := len(items) - 1
	for i, s := range items {
		switch {
		case i == last:
			b.WriteString(sepAnd)
		case i > 0:
			b.WriteString(sepComma)
		}
		b.WriteString(s)
	}
	return b.String()
}

// BuildQuery склеивает пары в строку запроса.
func BuildQuery(params [][2]string) string {
	if len(params) == 0 {
		return ""
	}
	n := len(params) - 1 // символы '&'
	for _, p := range params {
		n += len(p[0]) + 1 + len(p[1]) // key '=' value
	}
	var b strings.Builder
	b.Grow(n)
	for i, p := range params {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(p[0])
		b.WriteByte('=')
		b.WriteString(p[1])
	}
	return b.String()
}
