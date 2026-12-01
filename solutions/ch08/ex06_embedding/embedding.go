// Упражнение 8.6 — Встраивание (решение)
package embedding

import "strconv"

// Person — человек.
type Person struct {
	Name string
	Age  int
}

// Employee — сотрудник.
type Employee struct {
	Person
	Title  string
	Salary int
}

// Manager — руководитель.
type Manager struct {
	Employee
	Reports []*Employee
}

// Greeting возвращает приветствие человека.
func (p Person) Greeting() string {
	return "Привет, я " + p.Name
}

// Birthday увеличивает возраст на год. Меняет данные — получатель-указатель.
func (p *Person) Birthday() {
	p.Age++
}

// Greeting возвращает приветствие сотрудника (затеняет Person.Greeting).
// «Родительскую» версию вызываем явно через имя встроенного поля.
func (e Employee) Greeting() string {
	return e.Person.Greeting() + ", " + e.Title
}

// Raise повышает зарплату на percent процентов.
func (e *Employee) Raise(percent int) {
	e.Salary += e.Salary * percent / 100
}

// AddReport добавляет подчинённого.
// append меняет поле-срез структуры — поэтому получатель-указатель.
func (m *Manager) AddReport(e *Employee) {
	m.Reports = append(m.Reports, e)
}

// TeamSalary возвращает суммарную зарплату менеджера и подчинённых.
func (m *Manager) TeamSalary() int {
	total := m.Salary // продвинутое поле: m.Employee.Salary
	for _, e := range m.Reports {
		total += e.Salary
	}
	return total
}

// RaiseAll повышает зарплату менеджеру и всем подчинённым.
func (m *Manager) RaiseAll(percent int) {
	m.Raise(percent) // продвинутый метод: (&m.Employee).Raise(percent)
	// e — копия УКАЗАТЕЛЯ, но указывает на тот же Employee, что и у вызывающего,
	// поэтому повышение видно снаружи. Со срезом []Employee пришлось бы писать
	// m.Reports[i].Raise(percent).
	for _, e := range m.Reports {
		e.Raise(percent)
	}
}

// Describe возвращает описание человека: "Имя (возраст)".
func Describe(p Person) string {
	return p.Name + " (" + strconv.Itoa(p.Age) + ")"
}
