// Упражнение 1.1 — Привет, Go!
//
// Эталонное решение.
package hello

import "fmt"

// Greeting возвращает приветствие для name.
// Если имя пустое, приветствуем весь мир.
func Greeting(name string) string {
	if name == "" {
		name = "мир"
	}
	// Sprintf работает как Printf, но возвращает строку, а не печатает её.
	return fmt.Sprintf("Привет, %s!", name)
}

// VersionLine собирает строку вида "Go 1.23".
func VersionLine(major, minor int) string {
	// %d — целое в десятичной записи. Можно было бы склеить строки через +,
	// но тогда пришлось бы вручную преобразовывать int в строку (strconv.Itoa).
	return fmt.Sprintf("Go %d.%d", major, minor)
}
