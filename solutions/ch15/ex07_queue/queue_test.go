package queue

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

type got struct {
	v   int
	err error
}

func getAsync(q *Queue, ctx context.Context) <-chan got {
	ch := make(chan got, 1)
	go func() {
		v, err := q.Get(ctx)
		ch <- got{v, err}
	}()
	return ch
}

func TestFIFO(t *testing.T) {
	q := NewQueue()
	for i := 1; i <= 3; i++ {
		q.Put(i * 10)
	}
	if n := q.Len(); n != 3 {
		t.Errorf("Len() = %d, ожидалось 3", n)
	}
	var out []int
	for range 3 {
		select {
		case g := <-getAsync(q, context.Background()):
			if g.err != nil {
				t.Fatalf("Get = ошибка %v", g.err)
			}
			out = append(out, g.v)
		case <-time.After(time.Second):
			t.Fatal("Get зависла при непустой очереди")
		}
	}
	if !slices.Equal(out, []int{10, 20, 30}) {
		t.Errorf("порядок выдачи %v, ожидалось [10 20 30]", out)
	}
	if n := q.Len(); n != 0 {
		t.Errorf("Len() после выборки = %d, ожидалось 0", n)
	}
}

func TestGetWaitsForPut(t *testing.T) {
	q := NewQueue()
	ch := getAsync(q, context.Background())
	select {
	case g := <-ch:
		t.Fatalf("Get на пустой очереди вернула (%d, %v) сразу — должна ждать", g.v, g.err)
	case <-time.After(50 * time.Millisecond):
	}
	q.Put(42)
	select {
	case g := <-ch:
		if g.v != 42 || g.err != nil {
			t.Errorf("Get = (%d, %v), ожидалось (42, nil)", g.v, g.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Get не проснулась после Put")
	}
}

func TestGetCanceled(t *testing.T) {
	q := NewQueue()
	ctx, cancel := context.WithCancel(context.Background())
	ch := getAsync(q, ctx)
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case g := <-ch:
		if !errors.Is(g.err, context.Canceled) {
			t.Errorf("Get после cancel() = (%d, %v), ожидалось context.Canceled", g.v, g.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Get не прервалась отменой контекста (используй context.AfterFunc + Broadcast)")
	}
}

func TestGetTimeout(t *testing.T) {
	q := NewQueue()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	select {
	case g := <-getAsync(q, ctx):
		if !errors.Is(g.err, context.DeadlineExceeded) {
			t.Errorf("Get = (%d, %v), ожидалось context.DeadlineExceeded", g.v, g.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Get не прервалась по таймауту")
	}
}

func TestCanceledDoesNotStealItems(t *testing.T) {
	q := NewQueue()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	q.Put(1)
	// Элемент есть, но ctx отменён: допустимо и вернуть элемент, и вернуть
	// ошибку. Главное — если вернули ошибку, элемент остался в очереди.
	v, err := q.Get(ctx)
	if err != nil {
		if q.Len() != 1 {
			t.Errorf("Get вернула ошибку, но элемент пропал из очереди")
		}
	} else if v != 1 {
		t.Errorf("Get = %d, ожидалось 1", v)
	}
}

func TestConcurrent(t *testing.T) {
	q := NewQueue()
	const producers, perP = 10, 100
	var wg sync.WaitGroup
	results := make(chan int, producers*perP)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				v, err := q.Get(ctx)
				if err != nil {
					return
				}
				results <- v
				if len(results) == producers*perP {
					cancel() // всё получено — отпускаем остальных потребителей
				}
			}
		}()
	}
	for p := range producers {
		go func() {
			for i := range perP {
				q.Put(p*perP + i)
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("потребители не завершились")
	}
	close(results)
	seen := make(map[int]bool)
	for v := range results {
		if seen[v] {
			t.Fatalf("элемент %d выдан дважды", v)
		}
		seen[v] = true
	}
	if len(seen) != producers*perP {
		t.Errorf("получено %d уникальных элементов, ожидалось %d", len(seen), producers*perP)
	}
}
