// Упражнение 14.8 — Своя ErrGroup (решение)
package errgroup

import "sync"

// Group — группа горутин с общей ошибкой.
// Нулевое значение готово к работе: все поля либо имеют полезный нулевой
// вид (WaitGroup, Once, Mutex), либо инициализируются лениво (failed).
type Group struct {
	wg sync.WaitGroup

	errOnce sync.Once
	err     error

	mu     sync.Mutex
	failed chan struct{}

	sem chan struct{} // nil — без ограничения
}

// SetLimit ограничивает число одновременно работающих задач.
func (g *Group) SetLimit(n int) {
	if n <= 0 {
		g.sem = nil
		return
	}
	g.sem = make(chan struct{}, n)
}

// Go запускает f в отдельной горутине.
func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{} // блокируемся, пока не освободится слот
	}
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if g.sem != nil {
			defer func() { <-g.sem }()
		}
		if err := f(); err != nil {
			// Once гарантирует, что запомнится только первая ошибка, а канал
			// закроется ровно один раз, сколько бы задач ни упало одновременно.
			g.errOnce.Do(func() {
				g.err = err
				close(g.failedChan())
			})
		}
	}()
}

// Wait ждёт все задачи и возвращает первую ошибку.
// Чтение g.err после wg.Wait() безопасно: запись произошла в горутине до
// её wg.Done(), а Done happens-before возврата из Wait.
func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}

// Failed возвращает канал, закрываемый при первой ошибке.
func (g *Group) Failed() <-chan struct{} { return g.failedChan() }

// failedChan лениво создаёт канал под мьютексом: Failed() и первая ошибка
// могут случиться одновременно в разных горутинах.
func (g *Group) failedChan() chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.failed == nil {
		g.failed = make(chan struct{})
	}
	return g.failed
}
