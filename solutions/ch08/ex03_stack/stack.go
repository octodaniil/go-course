// Упражнение 8.3 — Стек (решение)
package stack

// Stack — стек целых чисел. Нулевое значение — пустой стек.
//
// Оба поля — nil-срезы в нулевом значении, а append к nil работает, поэтому
// конструктор не нужен.
type Stack struct {
	items []int
	mins  []int // mins[i] — минимум среди items[0..i]
}

// Push кладёт v на вершину стека.
// Получатель — указатель: append меняет заголовки срезов, хранящиеся в структуре.
func (s *Stack) Push(v int) {
	m := v
	if len(s.mins) > 0 {
		m = min(m, s.mins[len(s.mins)-1])
	}
	s.items = append(s.items, v)
	s.mins = append(s.mins, m)
}

// Pop снимает верхний элемент.
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	n := len(s.items) - 1
	v := s.items[n]
	// Укорачиваем срезы; массив остаётся, и следующий Push переиспользует место.
	s.items = s.items[:n]
	s.mins = s.mins[:n]
	return v, true
}

// Peek возвращает верхний элемент без удаления.
func (s *Stack) Peek() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	return s.items[len(s.items)-1], true
}

// Len возвращает количество элементов.
func (s *Stack) Len() int { return len(s.items) }

// Min возвращает минимальный элемент стека за O(1).
// Минимум для каждого «уровня» стека посчитан заранее при Push.
func (s *Stack) Min() (int, bool) {
	if len(s.mins) == 0 {
		return 0, false
	}
	return s.mins[len(s.mins)-1], true
}

// pairs сопоставляет закрывающей скобке открывающую.
var pairs = map[rune]rune{')': '(', ']': '[', '}': '{'}

// ValidBrackets проверяет правильность расстановки скобок (), [], {}.
func ValidBrackets(s string) bool {
	var st Stack // нулевое значение готово к работе
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			st.Push(int(r))
		case ')', ']', '}':
			top, ok := st.Pop()
			if !ok || rune(top) != pairs[r] {
				return false // закрывающая без пары или не той формы
			}
		}
	}
	return st.Len() == 0 // остались незакрытые — ошибка
}
