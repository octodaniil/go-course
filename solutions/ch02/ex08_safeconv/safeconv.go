// Упражнение 2.8 — Безопасные преобразования и границы типов
//
// Эталонное решение.
package safeconv

import "math"

// AbsInt64 возвращает модуль n и признак, что он представим в int64.
func AbsInt64(n int64) (int64, bool) {
	// В дополнительном коде отрицательных чисел на одно больше, чем
	// положительных: -math.MinInt64 снова равно math.MinInt64 (переполнение).
	if n == math.MinInt64 {
		return 0, false
	}
	if n < 0 {
		return -n, true
	}
	return n, true
}

// ToInt32 преобразует int64 в int32 с проверкой диапазона.
func ToInt32(n int64) (int32, bool) {
	// Нетипизированные константы math.MinInt32/MaxInt32 сами становятся int64
	// в сравнении с n — преобразования не нужны.
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, false
	}
	return int32(n), true
}

// AddUint64 складывает два uint64 и сообщает, не было ли переполнения.
func AddUint64(a, b uint64) (uint64, bool) {
	sum := a + b // при переполнении значение «заворачивается» по модулю 2^64
	// Если был перенос из старшего бита, сумма стала меньше слагаемого.
	// (Альтернатива — bits.Add64(a, b, 0), который возвращает перенос.)
	return sum, sum >= a
}

// SaturateInt8 преобразует float64 в int8 с насыщением на границах.
func SaturateInt8(f float64) int8 {
	switch {
	case math.IsNaN(f):
		// Все сравнения с NaN ложны, поэтому проверяем его первым.
		return 0
	case f >= math.MaxInt8:
		// Сюда же попадает +Inf. Сравнивать нужно ДО преобразования:
		// int8(f) для f вне диапазона даёт результат, зависящий от платформы.
		return math.MaxInt8
	case f <= math.MinInt8:
		return math.MinInt8
	default:
		// Здесь -128 < f < 127, и преобразование отбрасывает дробную часть
		// (округляет к нулю) — результат гарантированно в диапазоне int8.
		return int8(f)
	}
}
