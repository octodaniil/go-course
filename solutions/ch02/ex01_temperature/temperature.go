// Упражнение 2.1 — Температурные шкалы
//
// Эталонное решение.
package temperature

// Отдельные именованные типы не дают случайно сложить градусы Цельсия
// с градусами Фаренгейта: компилятор потребует явного преобразования.
type (
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
)

// Типизированные константы: у каждой сразу правильный тип Celsius.
const (
	AbsoluteZeroC Celsius = -273.15
	FreezingC     Celsius = 0
	BoilingC      Celsius = 100
)

// CToF переводит градусы Цельсия в градусы Фаренгейта.
func CToF(c Celsius) Fahrenheit {
	// Константы 9, 5 и 32 нетипизированные, поэтому они спокойно участвуют
	// в выражении с Celsius. А вот результат типа Celsius нужно явно
	// преобразовать в Fahrenheit — неявных преобразований в Go нет.
	return Fahrenheit(c*9/5 + 32)
}

// FToC переводит градусы Фаренгейта в градусы Цельсия.
func FToC(f Fahrenheit) Celsius {
	return Celsius((f - 32) * 5 / 9)
}

// CToK переводит градусы Цельсия в кельвины.
func CToK(c Celsius) Kelvin {
	// AbsoluteZeroC имеет тип Celsius, так что c - AbsoluteZeroC тоже Celsius.
	return Kelvin(c - AbsoluteZeroC)
}

// KToC переводит кельвины в градусы Цельсия.
func KToC(k Kelvin) Celsius {
	return Celsius(k) + AbsoluteZeroC
}
