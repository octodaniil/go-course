package limit

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func run(t *testing.T, limit int, tasks []func() error) []error {
	t.Helper()
	ch := make(chan []error, 1)
	go func() { ch <- RunLimited(limit, tasks) }()
	select {
	case errs := <-ch:
		return errs
	case <-time.After(5 * time.Second):
		t.Fatal("RunLimited не вернулась за 5с")
		return nil
	}
}

func TestErrorsByIndex(t *testing.T) {
	errA := errors.New("A")
	errC := errors.New("C")
	tasks := []func() error{
		func() error { time.Sleep(20 * time.Millisecond); return errA },
		func() error { return nil },
		func() error { return errC },
	}
	errs := run(t, 2, tasks)
	if len(errs) != 3 {
		t.Fatalf("len(errs) = %d, ожидалось 3", len(errs))
	}
	if errs[0] != errA || errs[1] != nil || errs[2] != errC {
		t.Errorf("errs = %v, ожидалось [A <nil> C] — ошибка должна лежать по индексу задачи", errs)
	}
}

func TestAllTasksRun(t *testing.T) {
	var done atomic.Int32
	tasks := make([]func() error, 50)
	for i := range tasks {
		tasks[i] = func() error { done.Add(1); return nil }
	}
	errs := run(t, 5, tasks)
	if len(errs) != 50 {
		t.Fatalf("len(errs) = %d, ожидалось 50", len(errs))
	}
	if n := done.Load(); n != 50 {
		t.Errorf("выполнено %d задач из 50 — RunLimited должна дождаться всех", n)
	}
}

func TestLimit(t *testing.T) {
	for _, limit := range []int{1, 3, 10, 0} {
		t.Run(fmt.Sprint("limit=", limit), func(t *testing.T) {
			var cur, peak atomic.Int32
			tasks := make([]func() error, 30)
			for i := range tasks {
				tasks[i] = func() error {
					n := cur.Add(1)
					for {
						p := peak.Load()
						if n <= p || peak.CompareAndSwap(p, n) {
							break
						}
					}
					time.Sleep(10 * time.Millisecond)
					cur.Add(-1)
					return nil
				}
			}
			run(t, limit, tasks)
			want := int32(max(limit, 1))
			if p := peak.Load(); p > want {
				t.Errorf("одновременно работало %d задач, лимит %d", p, want)
			}
			if want > 1 && peak.Load() < 2 {
				t.Errorf("при лимите %d задачи шли по одной — параллельности нет", want)
			}
		})
	}
}

func TestEmpty(t *testing.T) {
	errs := run(t, 3, nil)
	if len(errs) != 0 {
		t.Errorf("RunLimited(3, nil) = %v, ожидался пустой срез", errs)
	}
}
