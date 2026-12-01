// Упражнение 9.2 — Stringer (эталонное решение)
package stringer

import (
	"fmt"
	"strings"
)

// Все String() объявлены на получателе-значении: тогда fmt найдёт метод и у
// значения, и у указателя. Если бы String() был на *Point, то
// fmt.Println(Point{1, 2}) его бы не вызвал — значение Point не имеет метода
// из набора методов *Point.

// IPAddr — IPv4-адрес.
type IPAddr [4]byte

func (ip IPAddr) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}

// Celsius — температура в градусах Цельсия.
type Celsius float64

func (c Celsius) String() string {
	// Важно: нельзя писать fmt.Sprintf("%v°C", c) — %v снова вызовет String()
	// и получится бесконечная рекурсия. Приводим к float64, у которого
	// метода String нет.
	return fmt.Sprintf("%.1f°C", float64(c))
}

// Point — точка на плоскости.
type Point struct{ X, Y int }

func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

// Path — ломаная из точек.
type Path []Point

func (p Path) String() string {
	if len(p) == 0 {
		return "<empty>"
	}
	parts := make([]string, len(p))
	for i, pt := range p {
		parts[i] = pt.String()
	}
	return strings.Join(parts, " -> ")
}
