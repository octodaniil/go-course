// Упражнение 14.7 — Кэш с RWMutex и однократной загрузкой (решение)
package cache

import "sync"

// call — загрузка «в процессе». Поля val и err записываются ДО close(done),
// а читаются ПОСЛЕ <-done: закрытие канала happens-before приёма из него,
// поэтому ожидающие горутины гарантированно видят записанные значения.
type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// Cache — потокобезопасный кэш.
type Cache[K comparable, V any] struct {
	mu       sync.RWMutex
	items    map[K]V
	inflight map[K]*call[V]
}

// New создаёт пустой кэш.
func New[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{
		items:    make(map[K]V),
		inflight: make(map[K]*call[V]),
	}
}

// Get возвращает значение по ключу и признак его наличия.
// RLock: сколько угодно читателей могут работать одновременно.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[key]
	return v, ok
}

// Set сохраняет значение.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

// Len возвращает количество сохранённых значений.
func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// GetOrLoad возвращает значение из кэша или загружает его (однократно).
func (c *Cache[K, V]) GetOrLoad(key K, load func() (V, error)) (V, error) {
	// Быстрый путь: значение уже есть — обходимся разделяемой блокировкой.
	if v, ok := c.Get(key); ok {
		return v, nil
	}

	c.mu.Lock()
	// Повторная проверка под эксклюзивной блокировкой: между RUnlock и Lock
	// другая горутина могла успеть загрузить значение.
	if v, ok := c.items[key]; ok {
		c.mu.Unlock()
		return v, nil
	}
	// Кто-то уже грузит этот ключ — ждём его результата, не держа мьютекс.
	if cl, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.val, cl.err
	}
	// Мы первые: регистрируем загрузку и отпускаем мьютекс на время load,
	// чтобы не блокировать операции с другими ключами.
	cl := &call[V]{done: make(chan struct{})}
	c.inflight[key] = cl
	c.mu.Unlock()

	cl.val, cl.err = load()

	c.mu.Lock()
	if cl.err == nil {
		c.items[key] = cl.val // ошибки не кэшируем
	}
	delete(c.inflight, key)
	c.mu.Unlock()

	close(cl.done) // будим всех ожидающих
	return cl.val, cl.err
}
