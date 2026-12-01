// Упражнение 1.6 — Кассовый чек
//
// Эталонное решение.
package receipt

import (
	"fmt"
	"strings"
)

// Item — позиция в чеке.
type Item struct {
	Name  string
	Qty   int
	Price float64 // цена за единицу
}

const (
	rowFormat = "%-12.12s|%4d|%9.2f\n"
	separator = "------------+----+---------\n"
)

// Receipt формирует текст чека.
func Receipt(items []Item) string {
	// strings.Builder эффективно собирает строку по кусочкам: в отличие от
	// s += ..., он не создаёт новую строку на каждом шаге.
	var b strings.Builder

	// fmt.Fprintf пишет форматированный текст в любой io.Writer —
	// strings.Builder им является.
	fmt.Fprintf(&b, "%-12s|%4s|%9s\n", "Товар", "Кол", "Сумма")
	b.WriteString(separator)

	totalQty := 0
	total := 0.0
	for _, it := range items {
		sum := float64(it.Qty) * it.Price
		fmt.Fprintf(&b, rowFormat, it.Name, it.Qty, sum)
		totalQty += it.Qty
		total += sum
	}

	b.WriteString(separator)
	fmt.Fprintf(&b, rowFormat, "ИТОГО", totalQty, total)
	return b.String()
}
