package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func within(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s: не завершилось за %v", what, d)
	}
}

func TestGetSetLen(t *testing.T) {
	c := New[string, int]()
	if _, ok := c.Get("x"); ok {
		t.Error("Get из пустого кэша вернул ok = true")
	}
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("a", 10)
	if v, ok := c.Get("a"); !ok || v != 10 {
		t.Errorf("Get(\"a\") = (%d, %v), ожидалось (10, true)", v, ok)
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Errorf("Get(\"b\") = (%d, %v), ожидалось (2, true)", v, ok)
	}
	if n := c.Len(); n != 2 {
		t.Errorf("Len() = %d, ожидалось 2", n)
	}
}

func TestGetOrLoad(t *testing.T) {
	c := New[int, string]()
	calls := 0
	load := func() (string, error) { calls++; return "value", nil }
	for range 3 {
		v, err := c.GetOrLoad(7, load)
		if err != nil || v != "value" {
			t.Fatalf("GetOrLoad(7) = (%q, %v), ожидалось (\"value\", nil)", v, err)
		}
	}
	if calls != 1 {
		t.Errorf("load вызвана %d раз, ожидалось 1 — значение должно кэшироваться", calls)
	}
	if v, ok := c.Get(7); !ok || v != "value" {
		t.Errorf("после GetOrLoad Get(7) = (%q, %v)", v, ok)
	}
	// Уже сохранённое через Set значение не загружается.
	c.Set(8, "preset")
	v, _ := c.GetOrLoad(8, func() (string, error) {
		t.Error("load вызвана для существующего ключа")
		return "", nil
	})
	if v != "preset" {
		t.Errorf("GetOrLoad(8) = %q, ожидалось \"preset\"", v)
	}
}

func TestGetOrLoadErrorNotCached(t *testing.T) {
	c := New[string, int]()
	boom := errors.New("boom")
	_, err := c.GetOrLoad("k", func() (int, error) { return 0, boom })
	if !errors.Is(err, boom) {
		t.Fatalf("GetOrLoad вернула ошибку %v, ожидалась boom", err)
	}
	if _, ok := c.Get("k"); ok {
		t.Error("после ошибки загрузки значение не должно сохраняться")
	}
	v, err := c.GetOrLoad("k", func() (int, error) { return 5, nil })
	if err != nil || v != 5 {
		t.Errorf("повторный GetOrLoad = (%d, %v), ожидалось (5, nil)", v, err)
	}
}

func TestGetOrLoadOnce(t *testing.T) {
	c := New[string, int]()
	var calls atomic.Int32
	load := func() (int, error) {
		calls.Add(1)
		time.Sleep(50 * time.Millisecond)
		return 42, nil
	}
	var wg sync.WaitGroup
	var wrong atomic.Int32
	within(t, 5*time.Second, "100 одновременных GetOrLoad", func() {
		for range 100 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if v, err := c.GetOrLoad("hot", load); v != 42 || err != nil {
					wrong.Add(1)
				}
			}()
		}
		wg.Wait()
	})
	if n := calls.Load(); n != 1 {
		t.Errorf("load вызвана %d раз при 100 одновременных GetOrLoad, ожидалось ровно 1", n)
	}
	if n := wrong.Load(); n > 0 {
		t.Errorf("%d вызовов GetOrLoad вернули не (42, nil)", n)
	}
}

func TestLoadDoesNotBlockOtherKeys(t *testing.T) {
	c := New[string, int]()
	c.Set("b", 2)
	started := make(chan struct{})
	release := make(chan struct{})
	go c.GetOrLoad("a", func() (int, error) {
		close(started)
		<-release
		return 1, nil
	})
	select {
	case <-started:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("load для ключа \"a\" так и не была вызвана")
	}
	within(t, 500*time.Millisecond, "операции с другими ключами во время загрузки \"a\"", func() {
		if v, ok := c.Get("b"); !ok || v != 2 {
			t.Errorf("Get(\"b\") = (%d, %v), ожидалось (2, true)", v, ok)
		}
		c.Set("c", 3)
		if v, err := c.GetOrLoad("d", func() (int, error) { return 4, nil }); v != 4 || err != nil {
			t.Errorf("GetOrLoad(\"d\") = (%d, %v), ожидалось (4, nil)", v, err)
		}
		_ = c.Len()
	})
	close(release)
	var v int
	within(t, time.Second, "GetOrLoad(\"a\") после окончания загрузки", func() {
		v, _ = c.GetOrLoad("a", func() (int, error) { return 100, nil })
	})
	if v != 1 {
		t.Errorf("GetOrLoad(\"a\") = %d, ожидалось 1 (результат первой загрузки)", v)
	}
}

func TestConcurrentMixed(t *testing.T) {
	c := New[int, int]()
	var wg sync.WaitGroup
	within(t, 5*time.Second, "смешанная нагрузка", func() {
		for g := range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 200 {
					k := i % 10
					switch g % 3 {
					case 0:
						c.Set(k, i)
					case 1:
						c.Get(k)
					default:
						c.GetOrLoad(k+100, func() (int, error) { return k, nil })
					}
				}
			}()
		}
		wg.Wait()
	})
	if n := c.Len(); n != 20 {
		t.Errorf("Len() = %d, ожидалось 20 (10 ключей через Set и 10 через GetOrLoad)", n)
	}
	for k := range 10 {
		if v, ok := c.Get(k + 100); !ok || v != k {
			t.Errorf("Get(%d) = (%d, %v), ожидалось (%d, true)", k+100, v, ok, k)
		}
	}
}
