// Упражнение 6.3 — Сумма двух (решение)
package twosum

// TwoSum возвращает индексы i < j, для которых nums[i]+nums[j] == target.
//
// Один проход: для каждого j ищем в map «дополнение» target-nums[j] среди уже
// пройденных элементов. Поиск в map — O(1) в среднем, итого O(n) времени и O(n) памяти.
func TwoSum(nums []int, target int) (int, int, bool) {
	seen := make(map[int]int, len(nums)) // значение → индекс первого вхождения
	for j, v := range nums {
		// Сначала проверяем, потом добавляем: так nums[j] не сложится сам с собой.
		// Первый найденный j — минимальный, потому что идём слева направо.
		if i, ok := seen[target-v]; ok {
			return i, j, true
		}
		// Не перезаписываем: храним самый ранний индекс, чтобы i был минимальным.
		if _, ok := seen[v]; !ok {
			seen[v] = j
		}
	}
	return -1, -1, false
}
