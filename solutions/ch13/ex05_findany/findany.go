// Упражнение 13.5 — Найти любой, не потеряв горутины (решение)
package findany

// FindAny возвращает любой элемент, для которого check вернула true.
func FindAny(items []string, check func(string) bool) (string, bool) {
	type answer struct {
		item string
		ok   bool
	}

	// Буфер на len(items): у каждой горутины гарантированно есть место для
	// ответа, поэтому отправка никогда не блокируется. Даже когда мы вернёмся
	// после первого успеха и перестанем читать канал, оставшиеся горутины
	// доделают проверку, положат ответ в буфер и завершатся. Сам канал станет
	// мусором и будет собран GC — закрывать его не обязательно.
	results := make(chan answer, len(items))
	for _, it := range items {
		go func() {
			results <- answer{it, check(it)}
		}()
	}

	// Ровно len(items) приёмов: каждая горутина присылает ровно один ответ.
	for range items {
		if a := <-results; a.ok {
			return a.item, true
		}
	}
	return "", false
}
