// Итоговый проект 21.1 — Generic LRU-кэш с TTL
//
// Полное ТЗ — в главе 21, раздел «Проект 1». Кратко:
//
//	c := lru.New[string, *User](1000, 5*time.Minute)
//	c.Set("u:1", u)
//	u, ok := c.Get("u:1")
//
// Этап 1. LRU: хранит не больше capacity записей (capacity <= 0 — без
// ограничения). При переполнении вытесняется запись, к которой дольше всего
// не обращались. Get и Set делают запись «самой свежей». Keys() возвращает
// ключи живых записей от самой свежей к самой старой. Delete возвращает,
// был ли ключ.
//
// Этап 2. TTL: запись живёт ttl с момента последнего Set (ttl <= 0 — вечно).
// Get НЕ продлевает жизнь. Истёкшая запись для Get/Len/Keys не существует;
// удалять её можно лениво (при Get) и явно (PurgeExpired возвращает число
// удалённых). Время бери только из options.now — тесты подменяют часы.
//
// Этап 3. Stats: Hits, Misses, Evictions (только вытеснения по capacity).
//
// Этап 4. Потокобезопасность: все методы можно вызывать из разных горутин.
// Заметь: Get меняет порядок списка, поэтому RWMutex с RLock в Get НЕ
// подходит — нужен обычный Mutex.
//
// Подсказка: container/list (двусвязный список) + map[K]*list.Element дают
// O(1) на все операции: голова списка — самая свежая запись, хвост — кандидат
// на вытеснение. В list.Element.Value храни *entry[K, V] (ключ нужен, чтобы
// при вытеснении удалить запись из map).
package lru

import (
	"time"
)

// entry — запись кэша.
type entry[K comparable, V any] struct {
	key       K
	value     V
	expiresAt time.Time // нулевое значение — не истекает
}

// Cache — потокобезопасный LRU-кэш с TTL.
type Cache[K comparable, V any] struct {
	// TODO: добавь поля: мьютекс, capacity, ttl, options, список, map, stats
}

// New создаёт кэш.
func New[K comparable, V any](capacity int, ttl time.Duration, opts ...Option) *Cache[K, V] {
	// TODO: реализуй (не забудь применить opts к defaultOptions())
	return &Cache[K, V]{}
}

// Set добавляет или обновляет значение.
func (c *Cache[K, V]) Set(key K, value V) {
	// TODO: реализуй
}

// Get возвращает значение и true, если ключ есть и запись не истекла.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO: реализуй
	var zero V
	return zero, false
}

// Delete удаляет ключ и сообщает, был ли он в кэше.
func (c *Cache[K, V]) Delete(key K) bool {
	// TODO: реализуй
	return false
}

// Len возвращает число живых (не истёкших) записей.
func (c *Cache[K, V]) Len() int {
	// TODO: реализуй
	return 0
}

// Keys возвращает ключи живых записей от самой свежей к самой старой.
func (c *Cache[K, V]) Keys() []K {
	// TODO: реализуй
	return nil
}

// PurgeExpired удаляет все истёкшие записи и возвращает их число.
func (c *Cache[K, V]) PurgeExpired() int {
	// TODO: реализуй
	return 0
}

// Stats возвращает снимок счётчиков.
func (c *Cache[K, V]) Stats() Stats {
	// TODO: реализуй
	return Stats{}
}
