// Упражнение 12.1 — Map, Filter, Reduce
//
// Напиши классические функции высшего порядка один раз — для всех типов.
//
//	Map([]int{1, 2, 3}, strconv.Itoa)                      // []string{"1", "2", "3"}
//	Filter([]int{1, 2, 3, 4}, isEven)                      // []int{2, 4}
//	Reduce([]int{1, 2, 3}, 0, func(a, x int) int { ... })  // 6
//
// Требования:
//   - Map: для nil возвращает nil, для пустого (не nil) среза — пустой не-nil срез;
//     результат той же длины, что вход;
//   - Filter: возвращает новый срез, исходный не меняет;
//   - Reduce(s, init, f): acc = init, затем acc = f(acc, v) для каждого v;
//   - Contains(s, v): есть ли v в s (нужен ==, значит ограничение comparable);
//   - Index(s, pred): индекс первого элемента, для которого pred == true, иначе -1.
//
// Подсказка: сигнатуры уже даны — обрати внимание, сколько параметров типа
// у Map и Reduce и почему.
package mapfilter

// Map применяет f к каждому элементу.
func Map[T, U any](s []T, f func(T) U) []U {
	// TODO: реализуй
	return nil
}

// Filter оставляет элементы, для которых keep вернул true.
func Filter[T any](s []T, keep func(T) bool) []T {
	// TODO: реализуй
	return nil
}

// Reduce сворачивает срез в одно значение.
func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	// TODO: реализуй
	var zero A
	return zero
}

// Contains сообщает, есть ли v в s.
func Contains[T comparable](s []T, v T) bool {
	// TODO: реализуй
	return false
}

// Index возвращает индекс первого подходящего элемента или -1.
func Index[T any](s []T, pred func(T) bool) int {
	// TODO: реализуй
	return 0
}
