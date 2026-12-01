// Упражнение 5.1 — Сумма и максимум (решение)
package sum

// Sum возвращает сумму элементов nums.
// range по nil-срезу просто не выполнит ни одной итерации, поэтому
// отдельная проверка на nil не нужна.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Max возвращает максимальный элемент nums и true; для пустого среза — 0, false.
func Max(nums []int) (int, bool) {
	// Проверяем длину, а не nil: так одинаково обрабатываются nil и []int{}.
	if len(nums) == 0 {
		return 0, false
	}
	// Стартуем с первого элемента, а не с 0, — иначе для [-5 -2] получили бы 0.
	best := nums[0]
	for _, n := range nums[1:] {
		if n > best {
			best = n
		}
	}
	return best, true
}
