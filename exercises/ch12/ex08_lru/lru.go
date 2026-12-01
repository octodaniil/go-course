// Упражнение 12.8 — Дженерик LRU-кэш
//
// LRU (least recently used) — кэш фиксированной ёмкости: при переполнении
// вытесняется элемент, к которому дольше всего не обращались.
//
// Cache[K comparable, V any]:
//   - New[K, V](capacity) — ёмкость < 1 приводится к 1;
//   - OnEvict(f) *Cache — задать обработчик вытеснения f(key, value);
//     возвращает тот же кэш (для цепочки New(...).OnEvict(...));
//   - Get(k) (V, bool) — значение; ДЕЛАЕТ ключ самым свежим;
//   - Peek(k) (V, bool) — значение, порядок НЕ меняет;
//   - Put(k, v) — добавить или обновить (обновление тоже делает ключ самым
//     свежим); при превышении ёмкости вытеснить самый старый и вызвать onEvict;
//   - Delete(k) bool — удалить; true, если ключ был;
//   - Len() int;
//   - Keys() iter.Seq[K] и All() iter.Seq2[K, V] — от самого свежего к самому старому.
//
// Все операции, кроме итерации, — за O(1). Для этого нужны map (поиск) и
// двусвязный список (порядок). Типы entry и поля Cache уже объявлены.
//
// Подсказка: заведи вспомогательные методы pushFront, unlink, moveToFront.
// Подсказка: в entry хранится ключ — при вытеснении по хвосту списка нужно
// знать, что удалить из map.
package lru

import "iter"

type entry[K comparable, V any] struct {
	key        K
	val        V
	prev, next *entry[K, V]
}

// Cache — LRU-кэш.
type Cache[K comparable, V any] struct {
	cap        int
	items      map[K]*entry[K, V]
	head, tail *entry[K, V]
	onEvict    func(K, V)
}

// New создаёт кэш.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	// TODO: реализуй
	return &Cache[K, V]{}
}

// OnEvict задаёт обработчик вытеснения.
func (c *Cache[K, V]) OnEvict(f func(K, V)) *Cache[K, V] {
	// TODO: реализуй
	return c
}

// Get возвращает значение и отмечает ключ как использованный.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO: реализуй
	var zero V
	return zero, false
}

// Peek возвращает значение, не меняя порядок.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	// TODO: реализуй
	var zero V
	return zero, false
}

// Put добавляет или обновляет значение.
func (c *Cache[K, V]) Put(key K, val V) {
	// TODO: реализуй
}

// Delete удаляет ключ.
func (c *Cache[K, V]) Delete(key K) bool {
	// TODO: реализуй
	return false
}

// Len — число элементов.
func (c *Cache[K, V]) Len() int {
	// TODO: реализуй
	return 0
}

// Keys — ключи от свежего к старому.
func (c *Cache[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		// TODO: реализуй
	}
}

// All — пары от свежего к старому.
func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		// TODO: реализуй
	}
}
