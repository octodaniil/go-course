// Упражнение 20.6 — Найди и исправь ловушки (решение)
package traps

import (
	"fmt"
	"slices"
)

// 1. PointersTo возвращает указатели на элементы xs.
//
// Ловушка: v в `for _, v := range xs` — КОПИЯ элемента. С Go 1.22 у каждой
// итерации своя v, так что указатели хотя бы разные, но они всё равно
// указывают на копии, а не на xs[i]. Нужно брать адрес элемента среза.
func PointersTo(xs []int) []*int {
	res := make([]*int, 0, len(xs))
	for i := range xs {
		res = append(res, &xs[i])
	}
	return res
}

// User — пользователь.
type User struct {
	Name string
	Age  int
}

// 2. Birthday увеличивает возраст каждого пользователя на 1.
//
// Ловушка: u — копия структуры, u.Age++ меняет копию. Обращаемся по индексу.
func Birthday(users []User) {
	for i := range users {
		users[i].Age++
	}
}

// 3. CountWords считает, сколько раз встречается каждое слово.
//
// Ловушка: `var m map[K]V` — это nil map. Читать из неё можно, а запись
// паникует. Map нужно создать через make (или литерал).
func CountWords(words []string) map[string]int {
	counts := make(map[string]int, len(words))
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
//
// Ловушка «typed nil»: интерфейс error хранит пару (тип, значение).
// Возврат nil-указателя *AgeError даёт интерфейс (тип=*AgeError, значение=nil),
// который НЕ равен nil. Возвращай литерал nil явно.
func CheckAge(age int) error {
	if age < 0 || age > 150 {
		return &AgeError{Age: age}
	}
	return nil
}

// 5. WithSuffix возвращает новый срез: элементы base, затем s.
//
// Ловушка: если у base есть свободная ёмкость, append пишет прямо в общий
// массив, и два вызова перезаписывают один и тот же слот. slices.Concat
// всегда выделяет новый массив. (Альтернатива — «полное» выражение среза
// base[:len(base):len(base)], которое обнуляет запас ёмкости.)
func WithSuffix(base []string, s string) []string {
	return slices.Concat(base, []string{s})
}

// 6. Reverse разворачивает строку.
//
// Ловушка: строка — это байты UTF-8. Разворот байтов ломает многобайтовые
// символы. Работаем с рунами.
func Reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

// 7. Trace записывает шаги в журнал и добавляет "end:<последний шаг>".
//
// Ловушка: аргументы отложенного вызова вычисляются В МОМЕНТ defer.
// addEnd(&log, state) запомнил state == "start". Нужно отложить замыкание,
// которое прочитает state при выходе.
func Trace(steps []string) (log []string) {
	state := "start"
	defer func() { addEnd(&log, state) }()
	for _, s := range steps {
		state = s
		log = append(log, s)
	}
	return log
}

func addEnd(log *[]string, state string) {
	*log = append(*log, "end:"+state)
}
