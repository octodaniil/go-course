// Упражнение 14.5 — Fan-in: слияние каналов (решение)
package merge

import "sync"

// Merge сливает все входные каналы в один.
func Merge[T any](chans ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup

	// По горутине на вход: каждая блокируется только на своём канале, поэтому
	// медленный вход не мешает быстрым. (select здесь не подходит — число
	// веток select фиксируется при компиляции; для динамического числа
	// каналов есть reflect.Select, но горутины проще и быстрее.)
	wg.Add(len(chans))
	for _, ch := range chans {
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	// Закрываем выход, когда все копировщики закончили. При нуле входов
	// wg.Wait() вернётся сразу — получим закрытый канал, как и требуется.
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
