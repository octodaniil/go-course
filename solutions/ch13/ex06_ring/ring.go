// Упражнение 13.6 — Кольцо горутин (решение)
package ring

// Ring прогоняет токен по кольцу из n горутин laps раз и возвращает журнал.
func Ring(n, laps int) []int {
	if n <= 0 || laps <= 0 {
		return nil
	}
	total := n * laps

	// chans[i] — вход горутины i. Буфер 1: в кольце всегда ровно один токен,
	// поэтому одного места достаточно, чтобы отправка никогда не ждала —
	// в том числе при n == 1, когда горутина шлёт токен самой себе.
	chans := make([]chan []int, n)
	for i := range chans {
		chans[i] = make(chan []int, 1)
	}
	result := make(chan []int)

	for i := range n {
		in, next := chans[i], chans[(i+1)%n]
		go func() {
			// Каскадное закрытие: горутина i закрывает вход следующей, кроме
			// последней — её «следующий» это chans[0], закрытый в самой Ring.
			if i < n-1 {
				defer close(next)
			}
			for tok := range in {
				tok = append(tok, i) // владеем токеном — меняем без блокировок
				if len(tok) == total {
					result <- tok // круг окончен: отдаём токен наружу
					continue      // и ждём закрытия входа
				}
				next <- tok // передаём владение следующей горутине
			}
		}()
	}

	chans[0] <- make([]int, 0, total) // запускаем токен
	log := <-result
	close(chans[0]) // останавливаем кольцо: закрытия пройдут по цепочке
	return log
}
