// Упражнение 15.7 — Отменяемое ожидание на sync.Cond (решение)
package queue

import (
	"context"
	"sync"
)

// Queue — неограниченная FIFO-очередь с отменяемым Get.
type Queue struct {
	mu    sync.Mutex
	cond  *sync.Cond // cond.L == &mu
	items []int
}

// NewQueue создаёт пустую очередь.
func NewQueue() *Queue {
	q := &Queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

// Put добавляет элемент в конец очереди.
func (q *Queue) Put(v int) {
	q.mu.Lock()
	q.items = append(q.items, v)
	q.mu.Unlock()
	q.cond.Signal() // одного ждущего достаточно: добавился один элемент
}

// Get забирает элемент из начала очереди, ожидая его при необходимости.
func (q *Queue) Get(ctx context.Context) (int, error) {
	// AfterFunc запускает функцию в отдельной горутине, когда ctx отменят.
	// Мьютекс внутри обязателен: без него Broadcast мог бы произойти между
	// нашей проверкой ctx.Err() и входом в Wait — и пробуждение потерялось бы.
	stop := context.AfterFunc(ctx, func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		q.cond.Broadcast()
	})
	defer stop() // Get завершилась — функция больше не нужна

	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		q.cond.Wait() // атомарно отпускает mu и засыпает; просыпается с mu
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, nil
}

// Len возвращает число элементов в очереди.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}
