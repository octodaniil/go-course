// Упражнение 14.6 — Ограничение параллелизма (семафор) (решение)
package limit

import "sync"

// RunLimited выполняет tasks, не более limit одновременно.
func RunLimited(limit int, tasks []func() error) []error {
	if limit <= 0 {
		limit = 1
	}
	errs := make([]error, len(tasks))

	// Семафор: в буфере канала limit «слотов». Отправка занимает слот и
	// блокируется, когда все заняты; приём освобождает слот. Элементы типа
	// struct{} не занимают памяти — важно только их количество.
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, task := range tasks {
		sem <- struct{}{} // ждём свободный слот ДО запуска горутины
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }() // освобождаем слот при любом выходе
			errs[i] = task()
		}()
	}
	wg.Wait()
	return errs
}
