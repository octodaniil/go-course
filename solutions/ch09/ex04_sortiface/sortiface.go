// Упражнение 9.4 — sort.Interface (эталонное решение)
package sortiface

import "sort"

// Person — запись о человеке.
type Person struct {
	Name string
	Age  int
}

// ByAge сортирует по возрасту, при равном возрасте — по имени.
// Именованный тип над срезом — классический приём: срез сам по себе методов
// не имеет, а именованный тип может их получить.
type ByAge []Person

func (a ByAge) Len() int      { return len(a) }
func (a ByAge) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool {
	if a[i].Age != a[j].Age {
		return a[i].Age < a[j].Age
	}
	return a[i].Name < a[j].Name
}

var _ sort.Interface = ByAge(nil)

// By — функция сравнения. Тип-функция тоже может иметь методы!
type By func(a, b *Person) bool

// Sort сортирует people функцией by. Внутри мы собираем значение, которое
// реализует sort.Interface, «склеивая» данные и стратегию сравнения.
func (by By) Sort(people []Person) {
	sort.Sort(&personSorter{people: people, by: by})
}

type personSorter struct {
	people []Person
	by     By
}

func (s *personSorter) Len() int           { return len(s.people) }
func (s *personSorter) Swap(i, j int)      { s.people[i], s.people[j] = s.people[j], s.people[i] }
func (s *personSorter) Less(i, j int) bool { return s.by(&s.people[i], &s.people[j]) }

// SortDesc сортирует любые данные, реализующие sort.Interface, по убыванию.
// sort.Reverse — это обёртка-декоратор, которая просто меняет местами
// аргументы Less. Встраивание интерфейса делает её реализацию однострочной.
func SortDesc(data sort.Interface) {
	sort.Sort(sort.Reverse(data))
}

// Matrix — строки таблицы, сортируемые по столбцу Col.
type Matrix struct {
	Rows [][]int
	Col  int
}

func (m Matrix) Len() int           { return len(m.Rows) }
func (m Matrix) Swap(i, j int)      { m.Rows[i], m.Rows[j] = m.Rows[j], m.Rows[i] }
func (m Matrix) Less(i, j int) bool { return m.Rows[i][m.Col] < m.Rows[j][m.Col] }
