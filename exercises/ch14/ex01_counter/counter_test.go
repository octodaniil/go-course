package counter

import (
	"sync"
	"testing"
	"time"
)

type counterLike interface {
	Inc()
	Add(n int64)
	Value() int64
}

func impls() map[string]func() counterLike {
	return map[string]func() counterLike{
		"Counter":       func() counterLike { return &Counter{} },
		"AtomicCounter": func() counterLike { return &AtomicCounter{} },
	}
}

func TestSequential(t *testing.T) {
	for name, mk := range impls() {
		t.Run(name, func(t *testing.T) {
			c := mk()
			if v := c.Value(); v != 0 {
				t.Errorf("нулевое значение: Value() = %d, ожидалось 0", v)
			}
			c.Inc()
			c.Inc()
			c.Add(10)
			c.Add(-3)
			if v := c.Value(); v != 9 {
				t.Errorf("Inc, Inc, Add(10), Add(-3): Value() = %d, ожидалось 9", v)
			}
		})
	}
}

func TestConcurrent(t *testing.T) {
	const goroutines, perG = 200, 1000
	for name, mk := range impls() {
		t.Run(name, func(t *testing.T) {
			c := mk()
			var wg sync.WaitGroup
			for g := range goroutines {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range perG {
						if g%2 == 0 {
							c.Inc()
						} else {
							c.Add(2)
						}
					}
				}()
			}
			done := make(chan struct{})
			go func() { wg.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("горутины не завершились за 10с (дедлок? забытый Unlock?)")
			}
			want := int64(goroutines/2*perG + goroutines/2*perG*2)
			if v := c.Value(); v != want {
				t.Errorf("Value() = %d, ожидалось %d — часть операций потеряна (нет синхронизации?)", v, want)
			}
		})
	}
}

func TestConcurrentReadsAndWrites(t *testing.T) {
	for name, mk := range impls() {
		t.Run(name, func(t *testing.T) {
			c := mk()
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				for range 10000 {
					c.Inc()
				}
			}()
			go func() {
				defer wg.Done()
				prev := int64(0)
				for range 10000 {
					v := c.Value()
					if v < prev {
						t.Errorf("Value() уменьшилось: %d после %d", v, prev)
						return
					}
					prev = v
				}
			}()
			wg.Wait()
			if v := c.Value(); v != 10000 {
				t.Errorf("Value() = %d, ожидалось 10000", v)
			}
		})
	}
}
