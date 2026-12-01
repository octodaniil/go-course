// Упражнение 2.1 — Температурные шкалы
//
// Типы Celsius, Fahrenheit и Kelvin уже объявлены. Это разные типы, хотя у всех
// базовый тип float64: сложить Celsius и Fahrenheit без преобразования нельзя.
//
//  1. Объяви ТИПИЗИРОВАННЫЕ константы типа Celsius (замени заглушки ниже):
//     AbsoluteZeroC = -273.15, FreezingC = 0, BoilingC = 100.
//
// 2. Реализуй функции перевода:
//   - CToF(c) = c*9/5 + 32           CToF(100) == 212, CToF(-40) == -40
//   - FToC(f) = (f - 32) * 5 / 9      FToC(212) == 100
//   - CToK(c) = c + 273.15            CToK(0)   == 273.15
//   - KToC(k) = k - 273.15            KToC(0)   == -273.15
//
// Проверка: go test ./exercises/ch02/ex01_temperature
//
// Подсказка: результат выражения с Celsius имеет тип Celsius; чтобы вернуть
// Fahrenheit, нужно явное преобразование: Fahrenheit(...).
// Подсказка: в CToK/KToC используй константу AbsoluteZeroC, а не «магическое число».
package temperature

type (
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
)

// TODO: задай правильные значения констант.
const (
	AbsoluteZeroC Celsius = 0
	FreezingC     Celsius = -1
	BoilingC      Celsius = 0
)

// CToF переводит градусы Цельсия в градусы Фаренгейта.
func CToF(c Celsius) Fahrenheit {
	// TODO: реализуй
	return 0
}

// FToC переводит градусы Фаренгейта в градусы Цельсия.
func FToC(f Fahrenheit) Celsius {
	// TODO: реализуй
	return 0
}

// CToK переводит градусы Цельсия в кельвины.
func CToK(c Celsius) Kelvin {
	// TODO: реализуй
	return 0
}

// KToC переводит кельвины в градусы Цельсия.
func KToC(k Kelvin) Celsius {
	// TODO: реализуй
	return 0
}
