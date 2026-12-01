// Упражнение 8.4 — Связный список
//
// Реализуй односвязный список целых чисел. Каждый узел (node) хранит значение и
// указатель на следующий узел; у последнего узла next == nil. Сам список хранит указатели
// на первый (head) и последний (tail) узлы и длину — так PushBack и Len работают за O(1).
//
//	head → [1] → [2] → [3] → nil
//	                    ↑
//	                   tail
//
// Типы уже объявлены; поля менять можно, но нулевое значение List должно оставаться
// пустым списком, готовым к работе (var l List; l.PushBack(1)).
//
// Методы:
//   - PushFront(v) — добавить в начало; PushBack(v) — в конец (оба O(1));
//   - PopFront() (int, bool) — снять первый элемент (0, false для пустого списка);
//   - Len() int;
//   - Values() []int — все значения от головы к хвосту (для пустого — пустой срез/nil);
//   - Contains(v) bool;
//   - Remove(v) bool — удалить ПЕРВЫЙ узел со значением v; false, если такого нет;
//   - Reverse() — развернуть список на месте, НЕ создавая новых узлов (только меняя next).
//
// Подсказка: аккуратно обновляй tail! Он меняется при PushBack в пустой список, при
// PopFront последнего элемента, при Remove последнего узла и при Reverse.
// Подсказка (Remove): удобно хранить указатель на предыдущий узел prev; удаление узла cur —
// это prev.next = cur.next (а если cur — голова, то l.head = cur.next).
// Подсказка (Reverse): классический приём с тремя указателями prev, cur, next.
package linkedlist

type node struct {
	val  int
	next *node
}

// List — односвязный список. Нулевое значение — пустой список.
type List struct {
	head *node
	tail *node
	size int
}

// PushFront добавляет v в начало списка.
func (l *List) PushFront(v int) {
	// TODO: реализуй
}

// PushBack добавляет v в конец списка.
func (l *List) PushBack(v int) {
	// TODO: реализуй
}

// PopFront снимает первый элемент списка.
func (l *List) PopFront() (int, bool) {
	// TODO: реализуй
	return 0, false
}

// Len возвращает количество элементов.
func (l *List) Len() int {
	// TODO: реализуй
	return 0
}

// Values возвращает значения от головы к хвосту.
func (l *List) Values() []int {
	// TODO: реализуй
	return nil
}

// Contains сообщает, есть ли в списке значение v.
func (l *List) Contains(v int) bool {
	// TODO: реализуй
	return false
}

// Remove удаляет первый узел со значением v.
func (l *List) Remove(v int) bool {
	// TODO: реализуй
	return false
}

// Reverse разворачивает список на месте.
func (l *List) Reverse() {
	// TODO: реализуй
}
