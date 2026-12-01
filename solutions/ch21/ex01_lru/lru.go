// Итоговый проект 21.1 — Generic LRU-кэш с TTL (решение)
package lru

import (
	"container/list"
	"sync"
	"time"
)

// entry — запись кэша.
type entry[K comparable, V any] struct {
	key       K
	value     V
	expiresAt time.Time // нулевое значение — не истекает
}

// Cache — потокобезопасный LRU-кэш с TTL.
//
// Устройство: двусвязный список упорядочивает записи по свежести
// (Front — самая свежая), map даёт O(1)-доступ к элементу списка по ключу.
type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	ttl      time.Duration
	opts     options
	ll       *list.List
	items    map[K]*list.Element
	stats    Stats
}

// New создаёт кэш.
func New[K comparable, V any](capacity int, ttl time.Duration, opts ...Option) *Cache[K, V] {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}
	return &Cache[K, V]{
		capacity: capacity,
		ttl:      ttl,
		opts:     o,
		ll:       list.New(),
		items:    make(map[K]*list.Element),
	}
}

// expired сообщает, истекла ли запись к моменту now.
func (e *entry[K, V]) expired(now time.Time) bool {
	return !e.expiresAt.IsZero() && !now.Before(e.expiresAt)
}

// Set добавляет или обновляет значение.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiresAt time.Time
	if c.ttl > 0 {
		expiresAt = c.opts.now().Add(c.ttl)
	}

	if el, ok := c.items[key]; ok {
		e := el.Value.(*entry[K, V])
		e.value = value
		e.expiresAt = expiresAt
		c.ll.MoveToFront(el)
		return
	}

	el := c.ll.PushFront(&entry[K, V]{key: key, value: value, expiresAt: expiresAt})
	c.items[key] = el

	if c.capacity > 0 && c.ll.Len() > c.capacity {
		// Вытесняем самую старую запись (хвост списка). Если она к тому же
		// истекла, это не «вытеснение», а обычная уборка — не считаем её
		// в Evictions. Проверяем только хвост, чтобы Set оставался O(1).
		back := c.ll.Back()
		if !back.Value.(*entry[K, V]).expired(c.opts.now()) {
			c.stats.Evictions++
		}
		c.removeElement(back)
	}
}

// Get возвращает значение и true, если ключ есть и запись не истекла.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		var zero V
		return zero, false
	}
	e := el.Value.(*entry[K, V])
	if e.expired(c.opts.now()) {
		c.removeElement(el) // ленивое удаление
		c.stats.Misses++
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(el)
	c.stats.Hits++
	return e.value, true
}

// Delete удаляет ключ и сообщает, был ли он в кэше.
func (c *Cache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return false
	}
	c.removeElement(el)
	return true
}

// Len возвращает число живых (не истёкших) записей. O(n) при ttl > 0.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ttl <= 0 {
		return c.ll.Len()
	}
	now := c.opts.now()
	n := 0
	for el := c.ll.Front(); el != nil; el = el.Next() {
		if !el.Value.(*entry[K, V]).expired(now) {
			n++
		}
	}
	return n
}

// Keys возвращает ключи живых записей от самой свежей к самой старой.
func (c *Cache[K, V]) Keys() []K {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.opts.now()
	keys := make([]K, 0, c.ll.Len())
	for el := c.ll.Front(); el != nil; el = el.Next() {
		if e := el.Value.(*entry[K, V]); !e.expired(now) {
			keys = append(keys, e.key)
		}
	}
	return keys
}

// PurgeExpired удаляет все истёкшие записи и возвращает их число.
func (c *Cache[K, V]) PurgeExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.opts.now()
	n := 0
	for el := c.ll.Front(); el != nil; {
		next := el.Next() // запоминаем до удаления: Remove обнуляет связи
		if el.Value.(*entry[K, V]).expired(now) {
			c.removeElement(el)
			n++
		}
		el = next
	}
	return n
}

// Stats возвращает снимок счётчиков (копию — вызывающий не увидит гонок).
func (c *Cache[K, V]) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stats
}

// removeElement удаляет элемент из списка и map. Вызывать под мьютексом.
func (c *Cache[K, V]) removeElement(el *list.Element) {
	e := c.ll.Remove(el).(*entry[K, V])
	delete(c.items, e.key)
}
