// Упражнение 1.1 — Привет, Go!
//
// Это самое первое упражнение курса. Его цель — научиться запускать тесты
// и пользоваться fmt.Sprintf.
//
// 1. Реализуй Greeting(name string) string:
//   - Greeting("Гофер") == "Привет, Гофер!"
//   - Greeting("")      == "Привет, мир!"   (пустое имя → приветствуем мир)
//
// 2. Реализуй VersionLine(major, minor int) string:
//   - VersionLine(1, 23) == "Go 1.23"
//
// Проверка: go test ./exercises/ch01/ex01_hello
//
// Подсказка: fmt.Sprintf("Привет, %s!", name) возвращает готовую строку.
// Подсказка: для целых чисел используй глагол %d.
// Подсказка: сравнить строку с пустой можно так: if name == "" { ... }
package hello

// Greeting возвращает приветствие для name.
func Greeting(name string) string {
	// TODO: реализуй
	return ""
}

// VersionLine собирает строку вида "Go 1.23".
func VersionLine(major, minor int) string {
	// TODO: реализуй
	return ""
}
