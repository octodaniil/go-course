// Упражнение 13.3 — Стадии обработки на каналах (решение)
package stages

// Map применяет f к каждому значению из in.
//
// Все стадии устроены одинаково: владелец выходного канала — горутина
// стадии, поэтому именно она его и закрывает (defer close(out)). Цикл
// for range in завершается, когда предыдущая стадия закрывает свой выход, —
// так сигнал «данных больше нет» каскадом проходит по всей цепочке.
func Map(in <-chan int, f func(int) int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- f(v)
		}
	}()
	return out
}

// Filter пропускает значения, для которых keep возвращает true.
func Filter(in <-chan int, keep func(int) bool) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			if keep(v) {
				out <- v
			}
		}
	}()
	return out
}

// Sum возвращает сумму всех значений из in.
// Это сток: горутину не запускает, просто читает до закрытия канала.
func Sum(in <-chan int) int {
	s := 0
	for v := range in {
		s += v
	}
	return s
}
