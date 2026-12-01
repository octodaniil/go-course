package lazyconfig

import (
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLazy(t *testing.T) {
	var calls atomic.Int32
	c := New(func() (map[string]string, error) {
		calls.Add(1)
		return map[string]string{"host": "localhost", "port": "8080"}, nil
	})
	if c == nil {
		t.Fatal("New вернул nil")
	}
	if calls.Load() != 0 || c.Loaded() {
		t.Fatalf("New не должен вызывать загрузку: вызовов %d, Loaded=%v", calls.Load(), c.Loaded())
	}

	v, err := c.Get("host")
	if v != "localhost" || err != nil {
		t.Errorf(`Get("host") = (%q, %v), ожидалось ("localhost", nil)`, v, err)
	}
	if !c.Loaded() {
		t.Errorf("после Get Loaded() должен быть true")
	}
	_, err = c.Get("user")
	if !errors.Is(err, ErrMissing) || err.Error() != `get "user": missing key` {
		t.Errorf(`Get("user") = %v, ожидалось "get \"user\": missing key"`, err)
	}
	keys, err := c.Keys()
	if err != nil || !reflect.DeepEqual(keys, []string{"host", "port"}) {
		t.Errorf("Keys() = (%v, %v), ожидалось ([host port], nil)", keys, err)
	}
	if calls.Load() != 1 {
		t.Errorf("загрузка вызвана %d раз, ожидалось 1", calls.Load())
	}
}

func TestLoadError(t *testing.T) {
	errDisk := errors.New("disk error")
	var calls atomic.Int32
	c := New(func() (map[string]string, error) {
		calls.Add(1)
		return nil, errDisk
	})
	for i := 0; i < 3; i++ {
		_, err := c.Get("x")
		if !errors.Is(err, errDisk) || err.Error() != "load config: disk error" {
			t.Errorf("Get #%d: ошибка %v, ожидалось %q", i+1, err, "load config: disk error")
		}
	}
	if _, err := c.Keys(); !errors.Is(err, errDisk) {
		t.Errorf("Keys(): ошибка %v, ожидалось %v", err, errDisk)
	}
	if calls.Load() != 1 {
		t.Errorf("после ошибки загрузка не должна повторяться: вызовов %d", calls.Load())
	}
}

func TestConcurrent(t *testing.T) {
	var calls atomic.Int32
	c := New(func() (map[string]string, error) {
		calls.Add(1)
		time.Sleep(20 * time.Millisecond) // медленная загрузка
		return map[string]string{"k": "v"}, nil
	})

	done := make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if v, err := c.Get("k"); v != "v" || err != nil {
					t.Errorf(`Get("k") = (%q, %v) в горутине`, v, err)
				}
			}()
		}
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("горутины не завершились за 3 секунды")
	}
	if calls.Load() != 1 {
		t.Errorf("при 50 одновременных Get загрузка вызвана %d раз, ожидалось 1", calls.Load())
	}
}

func TestMemo(t *testing.T) {
	var calls atomic.Int32
	f := Memo(func() (string, error) {
		calls.Add(1)
		return "42", nil
	})
	if f == nil {
		t.Fatal("Memo вернул nil")
	}
	for i := 0; i < 3; i++ {
		if v, err := f(); v != "42" || err != nil {
			t.Errorf("вызов #%d = (%q, %v)", i+1, v, err)
		}
	}
	if calls.Load() != 1 {
		t.Errorf("Memo: функция вызвана %d раз, ожидалось 1", calls.Load())
	}
}
