package closures

import "testing"

func TestCounter(t *testing.T) {
	c1 := Counter()
	c2 := Counter()
	for want := 1; want <= 3; want++ {
		if got := c1(); got != want {
			t.Fatalf("c1() вызов #%d = %d, ожидалось %d", want, got, want)
		}
	}
	// Второй счётчик независим от первого.
	if got := c2(); got != 1 {
		t.Errorf("первый вызов второго счётчика = %d, ожидалось 1 (счётчики должны быть независимы)", got)
	}
	if got := c1(); got != 4 {
		t.Errorf("c1() после c2() = %d, ожидалось 4", got)
	}
}

func TestAccount(t *testing.T) {
	deposit, balance := Account(100)
	if got := balance(); got != 100 {
		t.Fatalf("balance() = %d, ожидалось 100", got)
	}
	if got := deposit(50); got != 150 {
		t.Errorf("deposit(50) = %d, ожидалось 150", got)
	}
	if got := deposit(-30); got != 120 {
		t.Errorf("deposit(-30) = %d, ожидалось 120", got)
	}
	if got := balance(); got != 120 {
		t.Errorf("balance() = %d, ожидалось 120 (deposit и balance должны делить одно состояние)", got)
	}

	d2, b2 := Account(0)
	d2(1)
	if b2() != 1 || balance() != 120 {
		t.Errorf("счета не независимы: b2() = %d, balance() = %d", b2(), balance())
	}
}

func TestFib(t *testing.T) {
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55}
	f := Fib()
	for i, w := range want {
		if got := f(); got != w {
			t.Fatalf("Fib: вызов #%d = %d, ожидалось %d", i+1, got, w)
		}
	}
	g := Fib()
	if got := g(); got != 0 {
		t.Errorf("новый генератор Fib начал с %d, ожидалось 0", got)
	}
}

func TestMultipliers(t *testing.T) {
	ms := Multipliers(5)
	if len(ms) != 5 {
		t.Fatalf("len(Multipliers(5)) = %d, ожидалось 5", len(ms))
	}
	for i, m := range ms {
		if got := m(10); got != i*10 {
			t.Errorf("Multipliers(5)[%d](10) = %d, ожидалось %d", i, got, i*10)
		}
	}
	if got := Multipliers(0); len(got) != 0 {
		t.Errorf("len(Multipliers(0)) = %d, ожидалось 0", len(got))
	}
}

func TestOnce(t *testing.T) {
	calls := 0
	f := Once(func() int {
		calls++
		return 42
	})
	if calls != 0 {
		t.Fatalf("Once вызвала функцию сразу, ещё до первого вызова результата")
	}
	for range 3 {
		if got := f(); got != 42 {
			t.Fatalf("f() = %d, ожидалось 42", got)
		}
	}
	if calls != 1 {
		t.Errorf("исходная функция вызвана %d раз, ожидалось 1", calls)
	}
}
