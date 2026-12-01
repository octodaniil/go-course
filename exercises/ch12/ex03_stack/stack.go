// Упражнение 12.3 — Дженерик-стек и очередь
//
// Stack[T] — стек (LIFO). Нулевое значение (var s Stack[int]) должно работать:
//   - Push(vs...) — кладёт элементы по порядку, последний окажется на вершине;
//   - Pop() (T, bool) — снимает вершину; для пустого — (нулевое значение, false);
//   - Peek() (T, bool) — смотрит вершину, не снимая;
//   - Len() int.
//
// Queue[T] — очередь (FIFO), нулевое значение тоже рабочее:
//   - Enqueue(v), Dequeue() (T, bool), Len().
//
// Сделай Dequeue за O(1): не сдвигай весь срез при каждом извлечении.
// Хороший вариант — кольцевой буфер (поля buf, head, count уже есть).
//
// Функции поверх типов:
//   - Reverse(s) — новый перевёрнутый срез (используй Stack);
//   - Balanced(s) — правильно ли расставлены скобки ()[]{} (прочие символы
//     игнорируются): "f(a[1], {b: 2})" -> true, "([)]" -> false.
//
// Подсказка: при Pop/Dequeue обнуляй освободившуюся ячейку (var zero T),
// чтобы не удерживать объекты от сборки мусора.
package stack

// Stack — стек на срезе.
type Stack[T any] struct {
	items []T
}

// Push кладёт элементы на вершину.
func (s *Stack[T]) Push(vs ...T) {
	// TODO: реализуй
}

// Pop снимает элемент с вершины.
func (s *Stack[T]) Pop() (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// Peek возвращает вершину, не снимая её.
func (s *Stack[T]) Peek() (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// Len — число элементов.
func (s *Stack[T]) Len() int {
	// TODO: реализуй
	return 0
}

// Queue — очередь FIFO.
type Queue[T any] struct {
	buf   []T
	head  int
	count int
}

// Enqueue добавляет элемент в конец.
func (q *Queue[T]) Enqueue(v T) {
	// TODO: реализуй
}

// Dequeue забирает элемент из начала.
func (q *Queue[T]) Dequeue() (T, bool) {
	// TODO: реализуй
	var zero T
	return zero, false
}

// Len — число элементов.
func (q *Queue[T]) Len() int {
	// TODO: реализуй
	return 0
}

// Reverse возвращает перевёрнутую копию среза.
func Reverse[T any](s []T) []T {
	// TODO: реализуй
	return nil
}

// Balanced проверяет баланс скобок.
func Balanced(s string) bool {
	// TODO: реализуй
	return false
}
