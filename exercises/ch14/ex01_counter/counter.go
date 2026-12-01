// Упражнение 14.1 — Безопасный счётчик
//
// Реализуй два потокобезопасных счётчика с одинаковым поведением:
//
//   - Counter — на sync.Mutex;
//   - AtomicCounter — на sync/atomic (тип atomic.Int64).
//
// Методы:
//
//	Inc()          — увеличить на 1;
//	Add(n int64)   — увеличить на n (n может быть отрицательным);
//	Value() int64  — текущее значение.
//
// Нулевое значение обоих типов должно быть готово к работе:
//
//	var c Counter
//	c.Inc()
//	c.Value() // 1
//
// Тест запускает сотни горутин, которые одновременно вызывают Inc/Add.
// Без синхронизации результат будет «плавать» (часть инкрементов потеряется),
// а `go test -race` сообщит о гонке данных.
//
// Подсказка: у Counter поля mu sync.Mutex и n int64; в методах —
// mu.Lock(); defer mu.Unlock(). Методы — с ресивером-указателем (мьютекс
// нельзя копировать!).
package counter

// Counter — счётчик, защищённый мьютексом.
type Counter struct {
	// TODO: добавь поля
}

// Inc увеличивает счётчик на 1.
func (c *Counter) Inc() {
	// TODO: реализуй
}

// Add увеличивает счётчик на n.
func (c *Counter) Add(n int64) {
	// TODO: реализуй
}

// Value возвращает текущее значение.
func (c *Counter) Value() int64 {
	// TODO: реализуй
	return 0
}

// AtomicCounter — счётчик на атомарных операциях.
type AtomicCounter struct {
	// TODO: добавь поля
}

// Inc увеличивает счётчик на 1.
func (c *AtomicCounter) Inc() {
	// TODO: реализуй
}

// Add увеличивает счётчик на n.
func (c *AtomicCounter) Add(n int64) {
	// TODO: реализуй
}

// Value возвращает текущее значение.
func (c *AtomicCounter) Value() int64 {
	// TODO: реализуй
	return 0
}
