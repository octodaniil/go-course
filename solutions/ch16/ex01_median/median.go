// Упражнение 16.1 — Найди и исправь: медиана (решение)
//
// Исправленные баги:
//  1. пустой срез: возвращалась ошибка nil вместо ErrEmpty;
//  2. sort.Float64s(nums) сортировал срез вызывающего — срез разделяет
//     базовый массив, поэтому «локальная» сортировка видна снаружи;
//  3. для чётной длины бралось одно значение вместо среднего двух серединных.
package median

import (
	"errors"
	"slices"
)

// ErrEmpty возвращается для пустого набора.
var ErrEmpty = errors.New("median: пустой набор")

// Median возвращает медиану nums.
func Median(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmpty
	}
	sorted := slices.Clone(nums) // копия: не трогаем данные вызывающего
	slices.Sort(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid], nil
	}
	return (sorted[mid-1] + sorted[mid]) / 2, nil
}
