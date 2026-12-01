//go:build go1.24

// Упражнение 22.6 — Слабый кэш на weak и AddCleanup (решение)
//
// Строка //go:build go1.24 поднимает версию языка этого файла до 1.24:
// модуль курса объявляет go 1.23, а пакет weak и runtime.AddCleanup
// появились в Go 1.24.
package weakcache

import (
	"runtime"
	"sync"
	"weak"
)

// Cache хранит значения, пока ими пользуется кто-то ещё. Сам кэш значения
// живыми не держит: в map лежат слабые указатели.
type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]weak.Pointer[V]
}

// New создаёт пустой кэш.
func New[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{m: make(map[K]weak.Pointer[V])}
}

// Get возвращает значение по ключу, если оно ещё живо.
func (c *Cache[K, V]) Get(key K) (*V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(key)
}

func (c *Cache[K, V]) getLocked(key K) (*V, bool) {
	wp, ok := c.m[key]
	if !ok {
		return nil, false
	}
	// Value() вернёт nil, если объект уже собран, даже если очистка ещё не
	// успела удалить запись из map.
	v := wp.Value()
	return v, v != nil
}

// Set кладёт значение в кэш (или заменяет старое).
func (c *Cache[K, V]) Set(key K, v *V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setLocked(key, v)
}

func (c *Cache[K, V]) setLocked(key K, v *V) {
	c.m[key] = weak.Make(v)
	// Когда v соберут — удалить запись. Важно: функция очистки и её аргумент
	// не должны ссылаться на v, иначе v будет достижим всегда и очистка не
	// запустится. Замыкание ссылается на c (а c хранит только слабые
	// указатели) и получает ключ аргументом.
	runtime.AddCleanup(v, c.evict, key)
}

// evict вызывается из очистки: удаляет запись, только если под ключом всё
// ещё мёртвое значение. Если ключ уже перезаписан живым значением — не трогаем.
func (c *Cache[K, V]) evict(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wp, ok := c.m[key]; ok && wp.Value() == nil {
		delete(c.m, key)
	}
}

// GetOrCreate возвращает живое значение или создаёт новое через create.
// Пока значение кем-то используется, все вызовы получают ОДИН И ТОТ ЖЕ
// указатель — это канонизация (как unique.Make, но для произвольных V).
func (c *Cache[K, V]) GetOrCreate(key K, create func() *V) *V {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.getLocked(key); ok {
		return v
	}
	v := create()
	c.setLocked(key, v)
	return v
}

// Len возвращает число записей (включая те, что уже собраны, но ещё не
// удалены очисткой, — очистка работает асинхронно).
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}
