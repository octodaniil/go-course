// Упражнение 1.3 — Таблица с выравниванием
//
// Эталонное решение.
package table

import "fmt"

// Формат строки таблицы вынесен в константы, чтобы заголовок и строки
// гарантированно имели одинаковую ширину колонок.
const (
	headerFormat = "%-12s|%4s|%9s"
	// %-12.12s: ширина 12, выравнивание влево, и точность 12 — для строк
	// точность означает «не больше 12 символов (рун)», то есть обрезку.
	rowFormat = "%-12.12s|%4d|%9.2f"
)

// Header возвращает заголовок таблицы.
func Header() string {
	return fmt.Sprintf(headerFormat, "Товар", "Кол", "Цена")
}

// Row возвращает одну строку таблицы.
func Row(item string, qty int, price float64) string {
	return fmt.Sprintf(rowFormat, item, qty, price)
}
