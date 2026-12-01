package clock

import (
	"sync"
	"testing"
	"time"
)

// fakeClock — тестовые часы: время стоит, пока тест не сдвинет его сам.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Проверка на этапе компиляции: оба типа реализуют Clock.
var (
	_ Clock = RealClock{}
	_ Clock = (*fakeClock)(nil)
)

func TestRealClock(t *testing.T) {
	before := time.Now()
	got := RealClock{}.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Errorf("RealClock.Now() = %v, ожидалось время между %v и %v", got, before, after)
	}
}

func TestExpiry(t *testing.T) {
	clk := newFakeClock()
	s := NewSessions(clk, 30*time.Minute)

	if s.Active("ann") {
		t.Error("несуществующая сессия активна")
	}
	s.Start("ann")
	if !s.Active("ann") {
		t.Fatal("сессия неактивна сразу после Start")
	}

	steps := []struct {
		advance time.Duration
		want    bool
	}{
		{29 * time.Minute, true},
		{59 * time.Second, true},
		{time.Second, false}, // ровно 30 минут — уже истекла
		{time.Hour, false},
	}
	total := time.Duration(0)
	for _, st := range steps {
		clk.Advance(st.advance)
		total += st.advance
		if got := s.Active("ann"); got != st.want {
			t.Errorf("через %v после Start: Active = %v, ожидалось %v", total, got, st.want)
		}
	}
}

func TestTouch(t *testing.T) {
	clk := newFakeClock()
	s := NewSessions(clk, 10*time.Minute)
	s.Start("bob")

	clk.Advance(9 * time.Minute)
	if !s.Touch("bob") {
		t.Fatal("Touch активной сессии вернул false")
	}
	clk.Advance(9 * time.Minute) // 18 минут от Start, 9 от Touch
	if !s.Active("bob") {
		t.Error("после Touch сессия должна продлиться на ttl от момента Touch")
	}
	clk.Advance(time.Minute) // ровно 10 минут от Touch
	if s.Active("bob") {
		t.Error("сессия должна истечь через ttl после последнего Touch")
	}
	if s.Touch("bob") {
		t.Error("Touch истёкшей сессии вернул true — истёкшие сессии не воскрешаются")
	}
	if s.Active("bob") {
		t.Error("после неудачного Touch сессия стала активной")
	}
	if s.Touch("nobody") {
		t.Error("Touch несуществующей сессии вернул true")
	}
}

func TestRestart(t *testing.T) {
	clk := newFakeClock()
	s := NewSessions(clk, time.Minute)
	s.Start("x")
	clk.Advance(2 * time.Minute)
	s.Start("x") // перезапуск истёкшей сессии
	if !s.Active("x") {
		t.Error("после повторного Start сессия должна быть активна")
	}
}

func TestCleanup(t *testing.T) {
	clk := newFakeClock()
	s := NewSessions(clk, time.Hour)
	s.Start("old1")
	s.Start("old2")
	clk.Advance(30 * time.Minute)
	s.Start("fresh")
	clk.Advance(30 * time.Minute) // old* истекли ровно сейчас, fresh жива

	if n := s.Cleanup(); n != 2 {
		t.Errorf("Cleanup() = %d, ожидалось 2", n)
	}
	if n := s.Cleanup(); n != 0 {
		t.Errorf("повторный Cleanup() = %d, ожидалось 0", n)
	}
	if !s.Active("fresh") {
		t.Error("Cleanup удалил активную сессию")
	}
	// Перезапуск удалённой сессии работает как новая сессия.
	s.Start("old1")
	if !s.Active("old1") {
		t.Error("сессия после Cleanup и Start неактивна")
	}
}

func TestConcurrentUse(t *testing.T) {
	clk := newFakeClock()
	s := NewSessions(clk, time.Minute)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := string(rune('a' + g))
			for range 200 {
				s.Start(id)
				s.Touch(id)
				s.Active(id)
				s.Cleanup()
			}
		}()
	}
	wg.Wait()
	for g := range 8 {
		if id := string(rune('a' + g)); !s.Active(id) {
			t.Errorf("сессия %q неактивна после конкурентной работы", id)
		}
	}
}
