// Упражнение 2.6 — Особенности чисел с плавающей точкой
//
// Эталонное решение.
package floats

import (
	"fmt"
	"math"
)

// AlmostEqual сравнивает числа с допуском eps.
func AlmostEqual(a, b, eps float64) bool {
	// Сравнивать float через == почти всегда ошибка: 0.1+0.2 != 0.3.
	return math.Abs(a-b) <= eps
}

// RoundTo округляет x до digits знаков после точки (половинки — от нуля).
func RoundTo(x float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	// math.Round округляет половинки «от нуля»: 2.5 → 3, -2.5 → -3.
	// Обрати внимание: 1.005 на самом деле хранится как 1.00499999999999989...,
	// поэтому RoundTo(1.005, 2) даст 1.0, а не 1.01. Для денег используй целые.
	return math.Round(x*p) / p
}

// FormatCents печатает сумму, заданную в копейках, как "рубли.копейки".
func FormatCents(c int64) string {
	// Деньги храним в целых копейках — так нет ошибок округления float.
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	// Целочисленное деление и остаток: 1234/100 == 12, 1234%100 == 34.
	// %02d дополняет копейки нулём слева: 5 → "05".
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}

// Classify определяет «вид» числа.
func Classify(x float64) string {
	switch {
	case math.IsNaN(x):
		// NaN не равен даже самому себе, поэтому x == math.NaN() не работает.
		return "NaN"
	case math.IsInf(x, 1):
		return "+Inf"
	case math.IsInf(x, -1):
		return "-Inf"
	case x == 0:
		// -0.0 == 0.0 — истина, так что «минус ноль» попадает сюда же.
		return "ноль"
	default:
		return "число"
	}
}
