// Упражнение 12.8 — Дженерик LRU-кэш (эталонное решение)
package lru

import "iter"

// entry — узел двусвязного списка, хранит и ключ (нужен при вытеснении,
// чтобы удалить запись из map), и значение.
type entry[K comparable, V any] struct {
	key        K
	val        V
	prev, next *entry[K, V]
}

// Cache — LRU-кэш фиксированной ёмкости: map даёт поиск за O(1), список —
// порядок использования за O(1). В голове списка — самый свежий элемент,
// в хвосте — кандидат на вытеснение.
type Cache[K comparable, V any] struct {
	cap        int
	items      map[K]*entry[K, V]
	head, tail *entry[K, V]
	onEvict    func(K, V)
}

// New создаёт кэш. Ёмкость меньше 1 приводится к 1.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{
		cap:   max(capacity, 1),
		items: make(map[K]*entry[K, V], capacity),
	}
}

// OnEvict задаёт обработчик вытеснения и возвращает кэш для цепочки.
func (c *Cache[K, V]) OnEvict(f func(K, V)) *Cache[K, V] {
	c.onEvict = f
	return c
}

// Get возвращает значение и отмечает ключ как недавно использованный.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	e, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	c.moveToFront(e)
	return e.val, true
}

// Peek возвращает значение, НЕ меняя порядок использования.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	if e, ok := c.items[key]; ok {
		return e.val, true
	}
	var zero V
	return zero, false
}

// Put добавляет или обновляет значение. При переполнении вытесняется
// давно неиспользуемый элемент.
func (c *Cache[K, V]) Put(key K, val V) {
	if e, ok := c.items[key]; ok {
		e.val = val
		c.moveToFront(e)
		return
	}
	e := &entry[K, V]{key: key, val: val}
	c.items[key] = e
	c.pushFront(e)
	if len(c.items) > c.cap {
		old := c.tail
		c.unlink(old)
		delete(c.items, old.key)
		if c.onEvict != nil {
			c.onEvict(old.key, old.val)
		}
	}
}

// Delete удаляет ключ. Возвращает true, если ключ был.
func (c *Cache[K, V]) Delete(key K) bool {
	e, ok := c.items[key]
	if !ok {
		return false
	}
	c.unlink(e)
	delete(c.items, key)
	return true
}

// Len — число элементов.
func (c *Cache[K, V]) Len() int { return len(c.items) }

// Keys — ключи от самого свежего к самому старому.
func (c *Cache[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for e := c.head; e != nil; e = e.next {
			if !yield(e.key) {
				return
			}
		}
	}
}

// All — пары ключ-значение от самого свежего к самому старому.
func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for e := c.head; e != nil; e = e.next {
			if !yield(e.key, e.val) {
				return
			}
		}
	}
}

// --- операции над списком ---

func (c *Cache[K, V]) pushFront(e *entry[K, V]) {
	e.prev, e.next = nil, c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}
}

func (c *Cache[K, V]) unlink(e *entry[K, V]) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev, e.next = nil, nil
}

func (c *Cache[K, V]) moveToFront(e *entry[K, V]) {
	if c.head == e {
		return
	}
	c.unlink(e)
	c.pushFront(e)
}
