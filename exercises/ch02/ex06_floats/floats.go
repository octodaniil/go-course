// Упражнение 2.6 — Особенности чисел с плавающей точкой
//
//  1. AlmostEqual(a, b, eps float64) bool — true, если |a - b| <= eps.
//     AlmostEqual(0.1+0.2, 0.3, 1e-9) == true  (а 0.1+0.2 == 0.3 — false!)
//
//  2. RoundTo(x float64, digits int) float64 — округлить до digits знаков
//     после точки; половинки округляются ОТ НУЛЯ:
//     RoundTo(3.14159, 2) == 3.14;  RoundTo(2.5, 0) == 3;  RoundTo(-2.5, 0) == -3.
//
//  3. FormatCents(c int64) string — сумма в копейках как строка "рубли.копейки":
//     FormatCents(1234) == "12.34";  FormatCents(5) == "0.05";
//     FormatCents(-1234) == "-12.34".  Не используй float!
//
//  4. Classify(x float64) string — вернуть:
//     "NaN" для NaN, "+Inf" / "-Inf" для бесконечностей, "ноль" для 0 и -0,
//     "число" для всего остального.
//
// Проверка: go test ./exercises/ch02/ex06_floats
//
// Подсказка: пакет math — Abs, Pow, Round, IsNaN, IsInf.
// Подсказка: x == math.NaN() всегда false. Почему?
// Подсказка: для копеек — целочисленное деление / и остаток %, формат %02d.
// Подсказка: Classify удобно писать через if/else или switch без условия (глава 3).
package floats

// AlmostEqual сравнивает числа с допуском eps.
func AlmostEqual(a, b, eps float64) bool {
	// TODO: реализуй
	return false
}

// RoundTo округляет x до digits знаков после точки.
func RoundTo(x float64, digits int) float64 {
	// TODO: реализуй
	return 0
}

// FormatCents печатает сумму, заданную в копейках, как "рубли.копейки".
func FormatCents(c int64) string {
	// TODO: реализуй
	return ""
}

// Classify определяет «вид» числа.
func Classify(x float64) string {
	// TODO: реализуй
	return ""
}
