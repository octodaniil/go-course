// Упражнение 14.1 — Безопасный счётчик (решение)
package counter

import (
	"sync"
	"sync/atomic"
)

// Counter — счётчик, защищённый мьютексом.
//
// Нулевое значение sync.Mutex — открытый мьютекс, поэтому и Counter{}
// сразу готов к работе. Мьютекс принято класть рядом с данными, которые он
// защищает, и над ними.
type Counter struct {
	mu sync.Mutex
	n  int64
}

// Inc увеличивает счётчик на 1.
func (c *Counter) Inc() { c.Add(1) }

// Add увеличивает счётчик на n.
func (c *Counter) Add(n int64) {
	c.mu.Lock()
	defer c.mu.Unlock() // defer — Unlock выполнится даже при панике
	c.n += n
}

// Value возвращает текущее значение.
// Читать тоже нужно под мьютексом: чтение одновременно с записью — гонка.
func (c *Counter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// AtomicCounter — счётчик на атомарных операциях.
//
// atomic.Int64 (Go 1.19+) удобнее функций atomic.AddInt64: значение нельзя
// случайно прочитать неатомарно, а на 32-битных платформах тип сам
// гарантирует нужное выравнивание.
type AtomicCounter struct {
	n atomic.Int64
}

// Inc увеличивает счётчик на 1.
func (c *AtomicCounter) Inc() { c.n.Add(1) }

// Add увеличивает счётчик на n.
func (c *AtomicCounter) Add(n int64) { c.n.Add(n) }

// Value возвращает текущее значение.
func (c *AtomicCounter) Value() int64 { return c.n.Load() }
