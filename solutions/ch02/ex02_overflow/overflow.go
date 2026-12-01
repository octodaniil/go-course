// Упражнение 2.2 — Переполнение целых
//
// Эталонное решение.
package overflow

import "math"

// AddInt8 складывает два int8. Возвращает сумму (с «заворачиванием» при
// переполнении) и признак ok: true, если результат поместился в int8.
func AddInt8(a, b int8) (int8, bool) {
	// Приём «расширить тип»: сумма двух int8 всегда помещается в int16,
	// поэтому считаем точно, а потом проверяем диапазон.
	wide := int16(a) + int16(b)
	ok := wide >= math.MinInt8 && wide <= math.MaxInt8
	// Преобразование int16 → int8 просто отбрасывает старшие биты —
	// это ровно то же, что дало бы переполнение при сложении в int8.
	return int8(wide), ok
}

// MulInt32 перемножает два int32 и сообщает, было ли переполнение.
func MulInt32(a, b int32) (int32, bool) {
	// Произведение двух int32 по модулю не больше 2^62 — влезает в int64.
	wide := int64(a) * int64(b)
	ok := wide >= math.MinInt32 && wide <= math.MaxInt32
	return int32(wide), ok
}

// ToUint8 преобразует int в uint8 и сообщает, не потерялось ли значение.
func ToUint8(n int) (uint8, bool) {
	// uint8(n) берёт младшие 8 бит: 300 → 44, -1 → 255.
	return uint8(n), n >= 0 && n <= math.MaxUint8
}
