// Упражнение 14.4 — Отменяемый конвейер (решение)
package pipeline

// Count отправляет 1, 2, 3, ... пока не закрыт done.
func Count(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; ; i++ {
			// Отправка может заблокироваться навсегда, если потребитель ушёл.
			// select с веткой done даёт ей «запасной выход».
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()
	return out
}

// Square возводит значения из in в квадрат.
func Square(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			// Приём тоже оборачиваем в select: вход может «замолчать», так и не
			// закрывшись, — без done мы ждали бы вечно.
			var v int
			select {
			case x, ok := <-in:
				if !ok {
					return
				}
				v = x
			case <-done:
				return
			}
			select {
			case out <- v * v:
			case <-done:
				return
			}
		}
	}()
	return out
}

// Take пропускает первые n значений из in.
// После n значений Take закрывает выход и выходит, НЕ дочитывая in: остановить
// верхние стадии — забота владельца done, а не Take.
func Take(done <-chan struct{}, in <-chan int, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for range n {
			select {
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			case <-done:
				return
			}
		}
	}()
	return out
}
