// Упражнение 3.5 — Поиск в сетке: метки break и continue
//
// Эталонное решение.
package gridsearch

// Find ищет первое вхождение target при обходе по строкам.
func Find(grid [][]int, target int) (row, col int, found bool) {
	row, col = -1, -1
	// Метка помечает ВНЕШНИЙ цикл. Обычный break прервал бы только
	// внутренний цикл, и внешний продолжил бы работу.
outer:
	for i, line := range grid {
		for j, v := range line {
			if v == target {
				row, col, found = i, j, true
				break outer
			}
		}
	}
	// В этой простой функции можно было сразу сделать return i, j, true —
	// часто это даже понятнее. Метка нужна, когда после цикла есть общий код.
	return row, col, found
}

// FirstNonNegativeRow возвращает индекс первой строки без отрицательных
// чисел или -1, если такой нет.
func FirstNonNegativeRow(grid [][]int) int {
nextRow:
	for i, line := range grid {
		for _, v := range line {
			if v < 0 {
				// Строка «испорчена» — переходим к следующей итерации ВНЕШНЕГО цикла.
				continue nextRow
			}
		}
		// Сюда попадаем, только если внутренний цикл прошёл до конца.
		return i
	}
	return -1
}

// CountRowsWithZero считает строки, в которых есть хотя бы один ноль.
func CountRowsWithZero(grid [][]int) int {
	count := 0
	for _, line := range grid {
		for _, v := range line {
			if v == 0 {
				count++
				// Обычного break достаточно: выходим из внутреннего цикла,
				// чтобы не посчитать строку дважды.
				break
			}
		}
	}
	return count
}
