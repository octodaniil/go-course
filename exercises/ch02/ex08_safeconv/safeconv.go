// Упражнение 2.8 — Безопасные преобразования и границы типов
//
// Преобразования между числовыми типами в Go никогда не паникуют: целые молча
// «заворачиваются», а float → int вне диапазона даёт значение, зависящее от
// реализации. Напиши функции, которые делают это безопасно.
//
//  1. AbsInt64(n int64) (int64, bool) — модуль числа и ok == true, если он
//     представим в int64. Единственное проблемное значение — math.MinInt64:
//     его модуль (2^63) не помещается в int64. Для него верни (0, false).
//     - AbsInt64(-5)            == (5, true)
//     - AbsInt64(math.MaxInt64) == (math.MaxInt64, true)
//     - AbsInt64(math.MinInt64) == (0, false)
//
//  2. ToInt32(n int64) (int32, bool) — преобразование с проверкой диапазона.
//     Если n не помещается в int32, верни (0, false).
//     - ToInt32(42)                == (42, true)
//     - ToInt32(math.MinInt32)     == (math.MinInt32, true)
//     - ToInt32(math.MaxInt32 + 1) == (0, false)
//
//  3. AddUint64(a, b uint64) (uint64, bool) — сумма и ok == false при
//     переполнении (результат при этом — завёрнутая сумма, как дал бы a + b).
//     - AddUint64(1, 2)              == (3, true)
//     - AddUint64(math.MaxUint64, 1) == (0, false)
//
//  4. SaturateInt8(f float64) int8 — преобразование float64 → int8 «с
//     насыщением»: дробная часть отбрасывается (к нулю, как у int(f));
//     значения больше 127 дают 127, меньше -128 дают -128; +Inf → 127,
//     -Inf → -128, NaN → 0.
//     - SaturateInt8(3.9)        == 3
//     - SaturateInt8(-3.9)       == -3
//     - SaturateInt8(1000)       == 127
//     - SaturateInt8(math.NaN()) == 0
//
// Проверка: go test ./exercises/ch02/ex08_safeconv
//
// Подсказка: границы типов — константы math.MinInt64, math.MaxInt32 и т. п.
// Подсказка: беззнаковая сумма переполнилась тогда и только тогда, когда
// результат меньше любого из слагаемых.
// Подсказка: NaN не равен ничему — проверяй его через math.IsNaN ПЕРВЫМ, потому
// что все сравнения с NaN ложны. Проверяй диапазон до преобразования int8(f).
package safeconv

// AbsInt64 возвращает модуль n и признак, что он представим в int64.
func AbsInt64(n int64) (int64, bool) {
	// TODO: реализуй
	return 0, false
}

// ToInt32 преобразует int64 в int32 с проверкой диапазона.
func ToInt32(n int64) (int32, bool) {
	// TODO: реализуй
	return 0, false
}

// AddUint64 складывает два uint64 и сообщает, не было ли переполнения.
func AddUint64(a, b uint64) (uint64, bool) {
	// TODO: реализуй
	return 0, false
}

// SaturateInt8 преобразует float64 в int8 с насыщением на границах.
func SaturateInt8(f float64) int8 {
	// TODO: реализуй
	return 0
}
