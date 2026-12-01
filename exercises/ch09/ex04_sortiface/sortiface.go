// Упражнение 9.4 — sort.Interface
//
// Пакет sort умеет сортировать что угодно, если это «что угодно» реализует
// sort.Interface: Len() int, Less(i, j int) bool, Swap(i, j int).
//
// Часть 1. ByAge — реализуй sort.Interface: сортировка по Age по возрастанию,
// при равном возрасте — по Name по возрастанию:
//
//	sort.Sort(ByAge(people))
//
// Часть 2. By — тип-функция сравнения. Реализуй метод (by By) Sort(people []Person),
// который сортирует срез, используя by как Less. Для этого заведи
// вспомогательный неэкспортируемый тип, реализующий sort.Interface:
//
//	By(func(a, b *Person) bool { return a.Name < b.Name }).Sort(people)
//
// Часть 3. SortDesc(data sort.Interface) — сортирует любые данные по убыванию.
//
// Часть 4. Matrix{Rows, Col} — реализуй sort.Interface: строки сортируются по
// значению в столбце Col по возрастанию.
//
// Подсказка: посмотри на sort.Reverse — это обёртка над sort.Interface.
// Подсказка: Swap должен менять местами элементы самого среза (у среза общий
// базовый массив, поэтому получатель-значение здесь работает).
package sortiface

import "sort"

// Person — запись о человеке.
type Person struct {
	Name string
	Age  int
}

// ByAge сортирует по возрасту, затем по имени.
type ByAge []Person

func (a ByAge) Len() int {
	// TODO: реализуй
	return 0
}

func (a ByAge) Swap(i, j int) {
	// TODO: реализуй
}

func (a ByAge) Less(i, j int) bool {
	// TODO: реализуй
	return false
}

// By — функция сравнения людей.
type By func(a, b *Person) bool

// Sort сортирует people с помощью by.
func (by By) Sort(people []Person) {
	// TODO: реализуй
}

// SortDesc сортирует data по убыванию.
func SortDesc(data sort.Interface) {
	// TODO: реализуй
}

// Matrix — строки таблицы, сортируемые по столбцу Col.
type Matrix struct {
	Rows [][]int
	Col  int
}

func (m Matrix) Len() int {
	// TODO: реализуй
	return 0
}

func (m Matrix) Swap(i, j int) {
	// TODO: реализуй
}

func (m Matrix) Less(i, j int) bool {
	// TODO: реализуй
	return false
}
