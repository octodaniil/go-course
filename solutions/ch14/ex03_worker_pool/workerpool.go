// Упражнение 14.3 — Пул воркеров (решение)
package workerpool

import "sync"

// Result — результат обработки одного задания.
type Result struct {
	Job   int
	Value int
	Err   error
}

// Pool запускает workers воркеров, обрабатывающих задания из jobs.
func Pool(workers int, jobs <-chan int, fn func(int) (int, error)) <-chan Result {
	if workers <= 0 {
		workers = 1
	}
	results := make(chan Result)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Воркеры конкурируют за задания из общего канала: кто свободен,
			// тот и забирает следующее. Балансировка нагрузки — бесплатно.
			for job := range jobs {
				v, err := fn(job)
				results <- Result{Job: job, Value: v, Err: err}
			}
		}()
	}

	// Канал результатов закрывает отдельная горутина-«сторож»: только она
	// знает момент, когда ВСЕ писатели закончили. Закрыть его в воркере
	// нельзя — другие воркеры получили бы панику «send on closed channel».
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
