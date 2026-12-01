// Упражнение 20.6 — Найди и исправь ловушки
//
// В этом файле семь функций, и каждая содержит одну классическую ловушку Go
// из раздела «Ловушки» главы 20. Код компилируется, go vet молчит, но тесты
// падают (а одна функция даже паникует). Найди ошибку в каждой функции и
// исправь её, НЕ меняя сигнатур.
//
//  1. PointersTo — указатели на элементы среза.
//  2. Birthday   — увеличить возраст всем пользователям.
//  3. CountWords — частотный словарь.
//  4. CheckAge   — проверка возраста, nil при успехе.
//  5. WithSuffix — новый срез с дополнительным элементом.
//  6. Reverse    — развернуть строку.
//  7. Trace      — журнал шагов с итоговой записью "end:<последний шаг>".
//
// Подсказка: range копирует значения; запись в nil map; интерфейс с
// типизированным nil; append и общий массив; байты против рун; аргументы
// defer вычисляются в момент defer, а не при выходе из функции.
package traps

import "fmt"

// 1. PointersTo возвращает указатели на элементы xs (через них можно менять xs).
func PointersTo(xs []int) []*int {
	res := make([]*int, 0, len(xs))
	for _, v := range xs {
		res = append(res, &v)
	}
	return res
}

// User — пользователь.
type User struct {
	Name string
	Age  int
}

// 2. Birthday увеличивает возраст каждого пользователя на 1.
func Birthday(users []User) {
	for _, u := range users {
		u.Age++
	}
}

// 3. CountWords считает, сколько раз встречается каждое слово.
// Для пустого входа возвращает пустую (не nil) map.
func CountWords(words []string) map[string]int {
	var counts map[string]int
	for _, w := range words {
		counts[w]++
	}
	return counts
}

// AgeError — ошибка некорректного возраста.
type AgeError struct{ Age int }

func (e *AgeError) Error() string {
	return fmt.Sprintf("некорректный возраст: %d", e.Age)
}

// 4. CheckAge возвращает nil для возраста 0..150 и *AgeError иначе.
func CheckAge(age int) error {
	var err *AgeError
	if age < 0 || age > 150 {
		err = &AgeError{Age: age}
	}
	return err
}

// 5. WithSuffix возвращает новый срез: элементы base, затем s.
// Ни base, ни результаты других вызовов не должны изменяться.
func WithSuffix(base []string, s string) []string {
	return append(base, s)
}

// 6. Reverse разворачивает строку (корректно для любых Unicode-символов
// из одной руны, например кириллицы и эмодзи).
func Reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

// 7. Trace записывает шаги в журнал, а при выходе добавляет запись
// "end:<последний шаг>" (или "end:start", если шагов не было).
func Trace(steps []string) (log []string) {
	state := "start"
	defer addEnd(&log, state)
	for _, s := range steps {
		state = s
		log = append(log, s)
	}
	return log
}

func addEnd(log *[]string, state string) {
	*log = append(*log, "end:"+state)
}
