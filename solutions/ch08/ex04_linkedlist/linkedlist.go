// Упражнение 8.4 — Связный список (решение)
package linkedlist

type node struct {
	val  int
	next *node
}

// List — односвязный список. Нулевое значение — пустой список:
// head == tail == nil, size == 0. Все методы корректно обрабатывают этот случай.
type List struct {
	head *node
	tail *node
	size int
}

// PushFront добавляет v в начало списка.
func (l *List) PushFront(v int) {
	n := &node{val: v, next: l.head} // escape analysis разместит узел в куче
	l.head = n
	if l.tail == nil { // список был пуст: новый узел — и голова, и хвост
		l.tail = n
	}
	l.size++
}

// PushBack добавляет v в конец списка.
func (l *List) PushBack(v int) {
	n := &node{val: v}
	if l.tail == nil {
		l.head, l.tail = n, n
	} else {
		l.tail.next = n
		l.tail = n
	}
	l.size++
}

// PopFront снимает первый элемент списка.
func (l *List) PopFront() (int, bool) {
	if l.head == nil {
		return 0, false
	}
	n := l.head
	l.head = n.next
	if l.head == nil {
		l.tail = nil // сняли последний узел — хвоста больше нет
	}
	l.size--
	return n.val, true
}

// Len возвращает количество элементов (O(1) благодаря полю size).
func (l *List) Len() int { return l.size }

// Values возвращает значения от головы к хвосту.
func (l *List) Values() []int {
	res := make([]int, 0, l.size)
	for n := l.head; n != nil; n = n.next {
		res = append(res, n.val)
	}
	return res
}

// Contains сообщает, есть ли в списке значение v.
func (l *List) Contains(v int) bool {
	for n := l.head; n != nil; n = n.next {
		if n.val == v {
			return true
		}
	}
	return false
}

// Remove удаляет первый узел со значением v.
func (l *List) Remove(v int) bool {
	var prev *node
	for cur := l.head; cur != nil; prev, cur = cur, cur.next {
		if cur.val != v {
			continue
		}
		if prev == nil {
			l.head = cur.next // удаляем голову
		} else {
			prev.next = cur.next
		}
		if cur == l.tail {
			l.tail = prev // удалили хвост: новый хвост — предыдущий узел (или nil)
		}
		l.size--
		return true
	}
	return false
}

// Reverse разворачивает список на месте: меняются только указатели next,
// новые узлы не создаются. O(n) времени, O(1) памяти.
func (l *List) Reverse() {
	var prev *node
	cur := l.head
	l.tail = l.head // бывшая голова станет хвостом
	for cur != nil {
		next := cur.next
		cur.next = prev
		prev, cur = cur, next
	}
	l.head = prev
}
