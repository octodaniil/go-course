// Упражнение 12.3 — Дженерик-стек и очередь (эталонное решение)
package stack

// Stack — стек на срезе. Нулевое значение готово к работе: nil-срез
// прекрасно принимает append.
type Stack[T any] struct {
	items []T
}

// Push кладёт элементы на вершину (последний аргумент окажется сверху).
func (s *Stack[T]) Push(vs ...T) {
	s.items = append(s.items, vs...)
}

// Pop снимает элемент с вершины.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	// Обнуляем ячейку: если T содержит указатели, иначе объект остался бы
	// достижим через базовый массив и не был бы собран GC.
	s.items[last] = zero
	s.items = s.items[:last]
	return v, true
}

// Peek возвращает вершину, не снимая её.
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Len — число элементов.
func (s *Stack[T]) Len() int { return len(s.items) }

// Queue — очередь FIFO на кольцевом буфере: и Enqueue, и Dequeue за O(1)
// (амортизированно), память переиспользуется.
type Queue[T any] struct {
	buf   []T
	head  int // индекс первого элемента
	count int
}

// Enqueue добавляет элемент в конец.
func (q *Queue[T]) Enqueue(v T) {
	if q.count == len(q.buf) {
		q.grow()
	}
	q.buf[(q.head+q.count)%len(q.buf)] = v
	q.count++
}

// grow удваивает буфер, раскладывая элементы по порядку с нуля.
func (q *Queue[T]) grow() {
	newBuf := make([]T, max(4, 2*len(q.buf)))
	for i := 0; i < q.count; i++ {
		newBuf[i] = q.buf[(q.head+i)%len(q.buf)]
	}
	q.buf, q.head = newBuf, 0
}

// Dequeue забирает элемент из начала.
func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if q.count == 0 {
		return zero, false
	}
	v := q.buf[q.head]
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.count--
	return v, true
}

// Len — число элементов.
func (q *Queue[T]) Len() int { return q.count }

// Reverse — дженерик-функция поверх дженерик-типа: переворачивает срез
// с помощью стека.
func Reverse[T any](s []T) []T {
	var st Stack[T]
	st.Push(s...)
	out := make([]T, 0, len(s))
	for st.Len() > 0 {
		v, _ := st.Pop()
		out = append(out, v)
	}
	return out
}

// Balanced проверяет баланс скобок ()[]{} — классическая задача на стек.
func Balanced(s string) bool {
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var st Stack[rune]
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			st.Push(r)
		case ')', ']', '}':
			top, ok := st.Pop()
			if !ok || top != pairs[r] {
				return false
			}
		}
	}
	return st.Len() == 0
}
