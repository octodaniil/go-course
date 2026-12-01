// Упражнение 13.2 — Генератор и сборщик (решение)
package generator

// Range возвращает канал с числами из полуинтервала [start, end).
//
// Тип результата <-chan int (только чтение): вызывающий код не сможет
// случайно что-то отправить в канал или закрыть его — закрывает канал
// только тот, кто в него пишет.
func Range(start, end int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // закрываем при любом выходе из горутины
		for i := start; i < end; i++ {
			ch <- i
		}
	}()
	return ch
}

// Repeat возвращает канал, в который n раз приходит value.
func Repeat(value string, n int) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for range n {
			ch <- value
		}
	}()
	return ch
}

// Collect читает канал до закрытия и возвращает все полученные значения.
func Collect(ch <-chan int) []int {
	var out []int
	for v := range ch { // цикл завершится, когда канал закроют и он опустеет
		out = append(out, v)
	}
	return out
}
