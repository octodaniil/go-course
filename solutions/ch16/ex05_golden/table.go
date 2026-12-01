// Упражнение 16.5 — Golden-файлы: рендер текстовой таблицы (решение)
package golden

import (
	"strings"
	"unicode/utf8"
)

// Render рисует таблицу.
func Render(header []string, rows [][]string) string {
	cols := len(header)
	if cols == 0 {
		return ""
	}

	// cell возвращает ячейку строки с учётом «рваных» строк.
	cell := func(row []string, i int) string {
		if i < len(row) {
			return row[i]
		}
		return ""
	}

	// Ширины считаем в рунах: len("Анна") == 8 байт, а на экране 4 символа.
	widths := make([]int, cols)
	for i, h := range header {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range rows {
		for i := range cols {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell(row, i)))
		}
	}

	var b strings.Builder
	writeRow := func(row []string) {
		for i := range cols {
			c := cell(row, i)
			b.WriteString("| ")
			b.WriteString(c)
			b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)+1))
		}
		b.WriteString("|\n")
	}

	writeRow(header)
	for _, w := range widths {
		b.WriteString("|")
		b.WriteString(strings.Repeat("-", w+2))
	}
	b.WriteString("|\n")
	for _, row := range rows {
		writeRow(row)
	}
	return b.String()
}
