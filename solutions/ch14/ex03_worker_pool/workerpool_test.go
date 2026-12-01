package workerpool

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func feed(n int) <-chan int {
	jobs := make(chan int, n) // буфер — чтобы тест не зависал, даже если пул не читает
	for i := range n {
		jobs <- i
	}
	close(jobs)
	return jobs
}

func collect(t *testing.T, results <-chan Result, timeout time.Duration) []Result {
	t.Helper()
	if results == nil {
		t.Fatal("Pool вернул nil-канал")
	}
	var out []Result
	deadline := time.After(timeout)
	for {
		select {
		case r, ok := <-results:
			if !ok {
				return out
			}
			out = append(out, r)
		case <-deadline:
			t.Fatalf("канал результатов не закрылся за %v (получено %d) — его нужно закрыть, когда все воркеры закончат", timeout, len(out))
			return nil
		}
	}
}

func TestPoolResults(t *testing.T) {
	results := Pool(4, feed(100), func(x int) (int, error) { return x * x, nil })
	got := collect(t, results, 3*time.Second)
	if len(got) != 100 {
		t.Fatalf("получено %d результатов, ожидалось 100", len(got))
	}
	seen := make(map[int]bool)
	for _, r := range got {
		if r.Err != nil {
			t.Errorf("задание %d: неожиданная ошибка %v", r.Job, r.Err)
		}
		if r.Value != r.Job*r.Job {
			t.Errorf("задание %d: Value = %d, ожидалось %d", r.Job, r.Value, r.Job*r.Job)
		}
		if seen[r.Job] {
			t.Errorf("задание %d обработано дважды", r.Job)
		}
		seen[r.Job] = true
	}
}

func TestPoolErrors(t *testing.T) {
	errOdd := errors.New("нечётное")
	results := Pool(3, feed(10), func(x int) (int, error) {
		if x%2 == 1 {
			return 0, fmt.Errorf("задание %d: %w", x, errOdd)
		}
		return x, nil
	})
	got := collect(t, results, 3*time.Second)
	if len(got) != 10 {
		t.Fatalf("получено %d результатов, ожидалось 10", len(got))
	}
	for _, r := range got {
		if r.Job%2 == 1 && !errors.Is(r.Err, errOdd) {
			t.Errorf("задание %d: Err = %v, ожидалась ошибка errOdd", r.Job, r.Err)
		}
		if r.Job%2 == 0 && r.Err != nil {
			t.Errorf("задание %d: Err = %v, ожидалось nil", r.Job, r.Err)
		}
	}
}

func TestPoolConcurrency(t *testing.T) {
	for _, workers := range []int{1, 4} {
		t.Run(fmt.Sprint("workers=", workers), func(t *testing.T) {
			var cur, peak atomic.Int32
			results := Pool(workers, feed(24), func(x int) (int, error) {
				n := cur.Add(1)
				for {
					p := peak.Load()
					if n <= p || peak.CompareAndSwap(p, n) {
						break
					}
				}
				time.Sleep(10 * time.Millisecond)
				cur.Add(-1)
				return x, nil
			})
			got := collect(t, results, 5*time.Second)
			if len(got) != 24 {
				t.Fatalf("получено %d результатов, ожидалось 24", len(got))
			}
			if p := peak.Load(); p > int32(workers) {
				t.Errorf("одновременно работало %d заданий, а воркеров %d", p, workers)
			}
			if workers > 1 && peak.Load() < 2 {
				t.Errorf("при %d воркерах задания выполнялись по одному", workers)
			}
		})
	}
}

func TestPoolEmptyJobs(t *testing.T) {
	got := collect(t, Pool(3, feed(0), func(x int) (int, error) { return x, nil }), time.Second)
	if len(got) != 0 {
		t.Errorf("для пустого jobs получено %d результатов", len(got))
	}
}

func TestPoolReturnsImmediately(t *testing.T) {
	jobs := make(chan int) // никто не пишет и не закрывает
	ch := make(chan (<-chan Result), 1)
	go func() { ch <- Pool(2, jobs, func(x int) (int, error) { return x, nil }) }()
	select {
	case r := <-ch:
		if r == nil {
			t.Fatal("Pool вернул nil-канал")
		}
	case <-time.After(time.Second):
		t.Fatal("Pool должен сразу вернуть канал, а не ждать окончания работы")
	}
	close(jobs) // отпускаем воркеров
}
