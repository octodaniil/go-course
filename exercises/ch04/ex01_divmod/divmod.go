// Упражнение 4.1 — Множественный возврат
//
// 1. DivMod(a, b int) (q, r int, ok bool) — частное и остаток по правилам Go
// (деление с округлением к нулю). При b == 0 — (0, 0, false), без паники!
// DivMod(7, 2) == (3, 1, true);  DivMod(-7, 2) == (-3, -1, true).
//
// 2. FloorDivMod(a, b int) (q, r int, ok bool) — деление с округлением
// ВНИЗ, как в Python: остаток имеет знак делителя, и всегда a == q*b + r.
// FloorDivMod(-7, 2) == (-4, 1, true);  FloorDivMod(7, -2) == (-4, -1, true).
// При b == 0 — (0, 0, false).
//
// 3. MinMax(xs []int) (lo, hi int, ok bool) — минимум и максимум среза.
// Для пустого среза — (0, 0, false).
//
// 4. Sorted(a, b int) (int, int) — вернуть два числа по возрастанию.
//
// Проверка: go test ./exercises/ch04/ex01_divmod
//
// Подсказка: FloorDivMod можно построить на DivMod: когда результат
// усечённого деления надо «поправить»?
// Подсказка: a, b = b, a — обмен значений без временной переменной.
// Подсказка: встроенные min и max работают с Go 1.21.
package divmod

// DivMod возвращает частное и остаток по правилам Go.
func DivMod(a, b int) (q, r int, ok bool) {
	// TODO: реализуй
	return 0, 0, false
}

// FloorDivMod делит с округлением вниз.
func FloorDivMod(a, b int) (q, r int, ok bool) {
	// TODO: реализуй
	return 0, 0, false
}

// MinMax возвращает минимум и максимум среза.
func MinMax(xs []int) (lo, hi int, ok bool) {
	// TODO: реализуй
	return 0, 0, false
}

// Sorted возвращает два числа в порядке возрастания.
func Sorted(a, b int) (int, int) {
	// TODO: реализуй
	return 0, 0
}
