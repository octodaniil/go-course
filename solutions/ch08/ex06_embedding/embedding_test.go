package embedding

import "testing"

func newManager() Manager {
	return Manager{
		Employee: Employee{
			Person: Person{Name: "Ольга", Age: 40},
			Title:  "руководитель отдела",
			Salary: 200_000,
		},
	}
}

func TestPerson(t *testing.T) {
	p := Person{Name: "Аня", Age: 20}
	if got, want := p.Greeting(), "Привет, я Аня"; got != want {
		t.Errorf("Person.Greeting() = %q, ожидалось %q", got, want)
	}
	p.Birthday()
	p.Birthday()
	if p.Age != 22 {
		t.Errorf("после двух Birthday() Age = %d, ожидалось 22", p.Age)
	}
	if got, want := Describe(p), "Аня (22)"; got != want {
		t.Errorf("Describe(%+v) = %q, ожидалось %q", p, got, want)
	}
}

func TestEmployeeShadowing(t *testing.T) {
	e := Employee{Person: Person{Name: "Борис", Age: 30}, Title: "инженер", Salary: 100_000}
	if got, want := e.Greeting(), "Привет, я Борис, инженер"; got != want {
		t.Errorf("Employee.Greeting() = %q, ожидалось %q", got, want)
	}
	if got, want := e.Person.Greeting(), "Привет, я Борис"; got != want {
		t.Errorf("e.Person.Greeting() = %q, ожидалось %q", got, want)
	}
	if e.Name != "Борис" {
		t.Errorf("продвинутое поле e.Name = %q, ожидалось %q", e.Name, "Борис")
	}
	e.Birthday() // продвинутый метод с получателем-указателем
	if e.Age != 31 {
		t.Errorf("после e.Birthday() Age = %d, ожидалось 31", e.Age)
	}
}

func TestRaise(t *testing.T) {
	tests := []struct {
		salary, percent, want int
	}{
		{100_000, 10, 110_000},
		{100_000, 0, 100_000},
		{99_999, 5, 104_998}, // 99999*5/100 = 4999 (целочисленно)
		{50_000, 100, 100_000},
	}
	for _, tt := range tests {
		e := Employee{Salary: tt.salary}
		e.Raise(tt.percent)
		if e.Salary != tt.want {
			t.Errorf("Salary %d после Raise(%d) = %d, ожидалось %d", tt.salary, tt.percent, e.Salary, tt.want)
		}
	}
}

func TestManagerPromotion(t *testing.T) {
	m := newManager()
	// Поля и методы продвигаются через два уровня встраивания.
	if m.Name != "Ольга" || m.Age != 40 || m.Title != "руководитель отдела" {
		t.Errorf("продвинутые поля: Name=%q Age=%d Title=%q", m.Name, m.Age, m.Title)
	}
	if got, want := m.Greeting(), "Привет, я Ольга, руководитель отдела"; got != want {
		t.Errorf("m.Greeting() = %q, ожидалось %q (метод Employee затеняет Person)", got, want)
	}
	m.Birthday()
	if m.Age != 41 {
		t.Errorf("после m.Birthday() Age = %d, ожидалось 41", m.Age)
	}
	if got, want := Describe(m.Person), "Ольга (41)"; got != want {
		t.Errorf("Describe(m.Person) = %q, ожидалось %q", got, want)
	}
}

func TestTeam(t *testing.T) {
	m := newManager()
	a := &Employee{Person: Person{Name: "Аня"}, Salary: 100_000}
	b := &Employee{Person: Person{Name: "Борис"}, Salary: 80_000}

	if got := m.TeamSalary(); got != 200_000 {
		t.Errorf("TeamSalary() без подчинённых = %d, ожидалось 200000", got)
	}
	m.AddReport(a)
	m.AddReport(b)
	if len(m.Reports) != 2 {
		t.Fatalf("после двух AddReport len(Reports) = %d, ожидалось 2", len(m.Reports))
	}
	if got := m.TeamSalary(); got != 380_000 {
		t.Errorf("TeamSalary() = %d, ожидалось 380000", got)
	}

	m.RaiseAll(10)
	if m.Salary != 220_000 {
		t.Errorf("после RaiseAll(10) зарплата менеджера = %d, ожидалось 220000", m.Salary)
	}
	if a.Salary != 110_000 || b.Salary != 88_000 {
		t.Errorf("после RaiseAll(10) зарплаты подчинённых %d и %d, ожидалось 110000 и 88000 (изменения должны быть видны через указатели)",
			a.Salary, b.Salary)
	}
	if got := m.TeamSalary(); got != 418_000 {
		t.Errorf("TeamSalary() после повышения = %d, ожидалось 418000", got)
	}
}
