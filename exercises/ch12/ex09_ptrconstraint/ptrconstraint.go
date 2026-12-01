// Упражнение 12.9 — Ограничения с методом на указателе
//
// Реализуй три дженерик-функции.
//
//  1. ParseAll[T, PT](items) — создаёт срез []T длины len(items) и заполняет
//     каждый элемент вызовом метода Set(items[i]), который объявлен на *T
//     (например, func (p *Port) Set(string) error). Ограничение Setter[T]
//     уже объявлено: его набор типов — ровно *T, плюс метод Set.
//     При первой же ошибке вернуть (nil, ошибку), обёрнутую как
//     "item <индекс>: <ошибка>" через %w. Для пустого входа — пустой срез и nil.
//     Вызов: ParseAll[Port]([]string{"80", "8080"}) — PT выводится сам.
//     Подсказка: p := PT(&out[i]) превращает *T в PT, у которого есть Set.
//
//  2. Filter[S ~[]E, E any](s, keep) — новый срез ТОГО ЖЕ типа S (для
//     type IDs []int вернуть IDs, а не []int) с элементами, для которых keep
//     вернул true. Исходный срез не менять.
//
//  3. FirstNonZero[T comparable](vals...) — первое значение, не равное
//     нулевому значению T, и true; если такого нет — нулевое значение и false.
//     Подсказка: var zero T.
package ptrconstraint

// Setter — ограничение: «указатель на T с методом Set».
type Setter[T any] interface {
	*T
	Set(string) error
}

// ParseAll создаёт значения T из строк через метод (*T).Set.
func ParseAll[T any, PT Setter[T]](items []string) ([]T, error) {
	// TODO: реализуй
	return nil, nil
}

// Filter возвращает элементы s, для которых keep вернул true.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	// TODO: реализуй
	return nil
}

// FirstNonZero возвращает первое ненулевое значение.
func FirstNonZero[T comparable](vals ...T) (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}
