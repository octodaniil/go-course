// Упражнение 3.5 — Поиск в сетке: метки break и continue
//
// Сетка — это срез срезов [][]int; строки могут быть разной длины.
// Перебирать её удобно двумя вложенными циклами:
//
//	for i, line := range grid {
//		for j, v := range line {
//			// grid[i][j] == v
//		}
//	}
//
// 1. Find(grid [][]int, target int) (row, col int, found bool) — найти
// ПЕРВОЕ вхождение target при обходе строка за строкой (слева направо,
// сверху вниз). Если не найдено — (-1, -1, false).
//
// 2. FirstNonNegativeRow(grid [][]int) int — индекс первой строки, в которой
// нет ни одного отрицательного числа (пустая строка подходит). Нет такой — -1.
//
// 3. CountRowsWithZero(grid [][]int) int — сколько строк содержат хотя бы
// один ноль (строка с тремя нулями считается один раз).
//
// Проверка: go test ./exercises/ch03/ex05_gridsearch
//
// Подсказка: break и continue действуют на самый внутренний цикл.
// Чтобы выйти из внешнего, поставь метку: outer: for ... { ... break outer }.
// Подсказка: continue с меткой переходит к следующей итерации помеченного цикла.
package gridsearch

// Find ищет первое вхождение target при обходе по строкам.
func Find(grid [][]int, target int) (row, col int, found bool) {
	// TODO: реализуй
	return 0, 0, false
}

// FirstNonNegativeRow возвращает индекс первой строки без отрицательных чисел.
func FirstNonNegativeRow(grid [][]int) int {
	// TODO: реализуй
	return 0
}

// CountRowsWithZero считает строки, в которых есть хотя бы один ноль.
func CountRowsWithZero(grid [][]int) int {
	// TODO: реализуй
	return 0
}
