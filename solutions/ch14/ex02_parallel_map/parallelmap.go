// Упражнение 14.2 — Параллельный Map с сохранением порядка (решение)
package parallelmap

import "sync"

// Map параллельно (не более workers одновременно) применяет f к элементам in.
func Map[T, R any](in []T, workers int, f func(T) R) []R {
	out := make([]R, len(in))
	if len(in) == 0 {
		return out
	}
	workers = max(1, min(workers, len(in))) // лишние воркеры только простаивали бы

	// Раздаём воркерам индексы. Результат пишется по индексу, поэтому порядок
	// сохраняется сам собой, без сортировки и без мьютекса: каждый out[i]
	// записывает ровно одна горутина.
	idx := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				out[i] = f(in[i])
			}
		}()
	}

	for i := range in {
		idx <- i
	}
	close(idx) // воркеры выйдут из range, когда разберут все индексы
	wg.Wait()  // после Wait все записи в out гарантированно видны
	return out
}
