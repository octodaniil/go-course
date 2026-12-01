package singleflight

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitFor ждёт, пока cond() не станет true, но не дольше d.
func waitFor(t *testing.T, d time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("не дождались за %v: %s", d, msg)
		}
		time.Sleep(time.Millisecond)
	}
}

type result struct {
	v      int
	err    error
	shared bool
}

func TestSingleCall(t *testing.T) {
	var g Group[int]
	calls := 0
	v, err, shared := g.Do("k", func() (int, error) {
		calls++
		return 42, nil
	})
	if v != 42 || err != nil || shared {
		t.Errorf("Do() = (%v, %v, %v), ожидалось (42, <nil>, false)", v, err, shared)
	}
	if calls != 1 {
		t.Errorf("fn вызвана %d раз, ожидался 1", calls)
	}
}

func TestDeduplicatesConcurrentCalls(t *testing.T) {
	var g Group[int]
	var calls atomic.Int32
	release := make(chan struct{})
	fn := func() (int, error) {
		calls.Add(1)
		<-release // держим вызов «в полёте», пока все не присоединятся
		return 7, nil
	}

	const n = 10
	results := make(chan result, n)
	var started sync.WaitGroup
	for range n {
		started.Add(1)
		go func() {
			started.Done()
			v, err, shared := g.Do("user:1", fn)
			results <- result{v, err, shared}
		}()
	}
	started.Wait()
	waitFor(t, 2*time.Second, func() bool { return calls.Load() >= 1 }, "fn так и не была вызвана")
	time.Sleep(50 * time.Millisecond) // даём остальным горутинам присоединиться к вызову
	close(release)

	for i := range n {
		select {
		case r := <-results:
			if r.v != 7 || r.err != nil {
				t.Errorf("вызов %d: Do() = (%v, %v), ожидалось (7, <nil>)", i, r.v, r.err)
			}
			if !r.shared {
				t.Errorf("вызов %d: shared = false, а результат получили %d вызывающих", i, n)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("получено только %d результатов из %d — кто-то завис", i, n)
		}
	}
	if c := calls.Load(); c != 1 {
		t.Errorf("fn вызвана %d раз для одновременных вызовов с одним ключом, ожидался 1", c)
	}
}

func TestDifferentKeysRunIndependently(t *testing.T) {
	var g Group[string]
	aStarted := make(chan struct{})
	bStarted := make(chan struct{})
	done := make(chan string, 2)

	go func() {
		v, _, _ := g.Do("a", func() (string, error) {
			close(aStarted)
			<-bStarted // «a» ждёт, пока запустится «b»: при общей блокировке на всё — дедлок
			return "A", nil
		})
		done <- v
	}()
	go func() {
		<-aStarted
		v, _, _ := g.Do("b", func() (string, error) {
			close(bStarted)
			return "B", nil
		})
		done <- v
	}()

	got := map[string]bool{}
	for range 2 {
		select {
		case v := <-done:
			got[v] = true
		case <-time.After(2 * time.Second):
			t.Fatal("вызовы с разными ключами не выполнились параллельно (или fn не вызывается)")
		}
	}
	if !got["A"] || !got["B"] {
		t.Errorf("получены результаты %v, ожидались A и B", got)
	}
}

func TestNotACache(t *testing.T) {
	var g Group[int]
	calls := 0
	fn := func() (int, error) {
		calls++
		return calls, nil
	}
	v1, _, _ := g.Do("k", fn)
	v2, _, _ := g.Do("k", fn)
	if calls != 2 || v1 != 1 || v2 != 2 {
		t.Errorf("последовательные вызовы: fn вызвана %d раз, результаты %d и %d; "+
			"ожидалось 2 вызова и результаты 1 и 2 (singleflight — не кэш)", calls, v1, v2)
	}
}

func TestErrorIsShared(t *testing.T) {
	var g Group[int]
	errBoom := errors.New("база недоступна")
	var calls atomic.Int32
	release := make(chan struct{})
	fn := func() (int, error) {
		calls.Add(1)
		<-release
		return 0, errBoom
	}

	const n = 5
	errs := make(chan error, n)
	for range n {
		go func() {
			_, err, _ := g.Do("k", fn)
			errs <- err
		}()
	}
	waitFor(t, 2*time.Second, func() bool { return calls.Load() >= 1 }, "fn так и не была вызвана")
	time.Sleep(50 * time.Millisecond)
	close(release)

	for i := range n {
		select {
		case err := <-errs:
			if !errors.Is(err, errBoom) {
				t.Errorf("вызов %d: ошибка %v, ожидалась %v", i, err, errBoom)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("получено только %d ошибок из %d", i, n)
		}
	}
	if c := calls.Load(); c != 1 {
		t.Errorf("fn вызвана %d раз, ожидался 1", c)
	}
}

func TestManyKeysConcurrently(t *testing.T) {
	var g Group[string]
	var wg sync.WaitGroup
	var bad atomic.Int32
	for i := range 100 {
		key := fmt.Sprint("k", i%10)
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err, _ := g.Do(key, func() (string, error) {
				time.Sleep(time.Millisecond)
				return "v-" + key, nil
			})
			if v != "v-"+key || err != nil {
				bad.Add(1)
			}
		}()
	}
	ch := make(chan struct{})
	go func() { wg.Wait(); close(ch) }()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("100 вызовов не завершились за 5 секунд")
	}
	if n := bad.Load(); n != 0 {
		t.Errorf("%d вызовов из 100 получили чужой или пустой результат", n)
	}
}
