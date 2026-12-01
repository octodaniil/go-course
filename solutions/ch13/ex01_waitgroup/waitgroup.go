// Упражнение 13.1 — Запусти всех и дождись (решение)
package waitgroup

import "sync"

// RunAll запускает каждую функцию в отдельной горутине и ждёт завершения всех.
func RunAll(fns ...func()) {
	var wg sync.WaitGroup
	for _, fn := range fns {
		// Add вызываем ДО запуска горутины: если сделать это внутри горутины,
		// wg.Wait() может успеть увидеть счётчик 0 и вернуться раньше времени.
		wg.Add(1)
		go func() {
			defer wg.Done() // Done в defer — сработает, даже если fn запаникует
			fn()            // с Go 1.22 fn — своя переменная на каждой итерации
		}()
	}
	wg.Wait()
}

// ParallelSum считает сумму nums в parts горутинах.
func ParallelSum(nums []int, parts int) int {
	if parts <= 0 {
		parts = 1
	}
	if parts > len(nums) {
		parts = len(nums)
	}
	if parts == 0 { // пустой срез
		return 0
	}

	// Каждая горутина пишет только в свою ячейку partial[i] — разные элементы
	// среза это разные переменные, гонки данных нет, мьютекс не нужен.
	partial := make([]int, parts)
	chunk := (len(nums) + parts - 1) / parts // округление вверх

	var wg sync.WaitGroup
	for i := range parts {
		lo := i * chunk
		hi := min(lo+chunk, len(nums))
		if lo >= hi {
			break // при округлении вверх последние куски могут оказаться пустыми
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := 0
			for _, v := range nums[lo:hi] {
				s += v
			}
			partial[i] = s
		}()
	}
	wg.Wait() // Wait даёт гарантию happens-before: все записи в partial видны здесь

	total := 0
	for _, s := range partial {
		total += s
	}
	return total
}
