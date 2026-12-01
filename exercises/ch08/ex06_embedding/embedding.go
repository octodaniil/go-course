// Упражнение 8.6 — Встраивание
//
// Типы ниже уже объявлены и связаны встраиванием:
//
//	Manager ── встраивает ──▶ Employee ── встраивает ──▶ Person
//
// Благодаря продвижению у Manager есть поля m.Name, m.Age (из Person), m.Title, m.Salary
// (из Employee) и методы всех трёх типов. Реализуй методы.
//
// Person:
//   - Greeting() string — "Привет, я <Name>";
//   - Birthday() — увеличивает возраст на 1 (меняет получатель).
//
// Employee:
//   - Greeting() string — ЗАТЕНЯЕТ Person.Greeting и возвращает
//     "Привет, я <Name>, <Title>". Используй Person.Greeting внутри: e.Person.Greeting();
//   - Raise(percent int) — повышает зарплату на percent процентов (целочисленно:
//     Salary += Salary * percent / 100).
//
// Manager:
//   - AddReport(e *Employee) — добавляет подчинённого;
//   - TeamSalary() int — зарплата менеджера плюс зарплаты всех подчинённых;
//   - RaiseAll(percent int) — повышает зарплату себе и всем подчинённым. Используй
//     продвинутый метод Raise: для себя — m.Raise(percent). Подчинённые хранятся как
//     указатели, поэтому повышение должно быть видно через исходные переменные.
//
// Функция Describe(p Person) string возвращает "<Name> (<Age>)". Обрати внимание: чтобы
// передать в неё менеджера, нужно написать Describe(m.Person) — Manager не «является»
// Person, встраивание — не наследование.
//
// Подсказка: Birthday и Raise меняют данные — им нужен получатель-указатель. Вызов
// m.Birthday() для переменной m типа Manager всё равно сработает: m адресуема, и
// компилятор сам возьмёт адрес встроенного поля: (&m.Employee.Person).Birthday().
package embedding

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
	// TODO: реализуй
	return ""
}

// Birthday увеличивает возраст на год.
func (p *Person) Birthday() {
	// TODO: реализуй
}

// Greeting возвращает приветствие сотрудника (затеняет Person.Greeting).
func (e Employee) Greeting() string {
	// TODO: реализуй
	return ""
}

// Raise повышает зарплату на percent процентов.
func (e *Employee) Raise(percent int) {
	// TODO: реализуй
}

// AddReport добавляет подчинённого.
func (m *Manager) AddReport(e *Employee) {
	// TODO: реализуй
}

// TeamSalary возвращает суммарную зарплату менеджера и подчинённых.
func (m *Manager) TeamSalary() int {
	// TODO: реализуй
	return 0
}

// RaiseAll повышает зарплату менеджеру и всем подчинённым.
func (m *Manager) RaiseAll(percent int) {
	// TODO: реализуй
}

// Describe возвращает описание человека: "Имя (возраст)".
func Describe(p Person) string {
	// TODO: реализуй (пригодится strconv.Itoa — не забудь импорт)
	return ""
}
