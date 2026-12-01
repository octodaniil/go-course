package pipeline

import (
	"runtime"
	"slices"
	"testing"
	"time"
)

func recvAll(t *testing.T, ch <-chan int) []int {
	t.Helper()
	if ch == nil {
		t.Fatal("стадия вернула nil-канал")
	}
	var got []int
	deadline := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-deadline:
			t.Fatalf("канал не закрылся за 2с (получено %v)", got)
			return nil
		}
	}
}

func waitGoroutines(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("после close(done) горутин %d, было %d — стадии не завершились (утечка)", n, before)
	}
}

func source(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestCountTake(t *testing.T) {
	before := runtime.NumGoroutine()
	done := make(chan struct{})
	got := recvAll(t, Take(done, Count(done), 5))
	if !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("Take(Count, 5) = %v, ожидалось [1 2 3 4 5]", got)
	}
	close(done)
	waitGoroutines(t, before)
}

func TestFullPipeline(t *testing.T) {
	before := runtime.NumGoroutine()
	done := make(chan struct{})
	got := recvAll(t, Take(done, Square(done, Count(done)), 4))
	if !slices.Equal(got, []int{1, 4, 9, 16}) {
		t.Errorf("Take(Square(Count), 4) = %v, ожидалось [1 4 9 16]", got)
	}
	close(done)
	waitGoroutines(t, before)
}

func TestSquareFinite(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	got := recvAll(t, Square(done, source(2, -3, 0)))
	if !slices.Equal(got, []int{4, 9, 0}) {
		t.Errorf("Square(2, -3, 0) = %v, ожидалось [4 9 0]", got)
	}
}

func TestTakeMoreThanAvailable(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	got := recvAll(t, Take(done, source(7, 8), 10))
	if !slices.Equal(got, []int{7, 8}) {
		t.Errorf("Take(источник из 2 значений, 10) = %v, ожидалось [7 8]", got)
	}
}

func TestTakeZero(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	got := recvAll(t, Take(done, Count(done), 0))
	if len(got) != 0 {
		t.Errorf("Take(Count, 0) = %v, ожидался пустой результат", got)
	}
}

func TestCancelWithoutReading(t *testing.T) {
	// Никто не читает выход: стадии висят на отправке, пока не закроют done.
	before := runtime.NumGoroutine()
	done := make(chan struct{})
	out := Square(done, Count(done))
	if out == nil {
		t.Fatal("Square вернула nil-канал")
	}
	time.Sleep(20 * time.Millisecond)
	close(done)
	waitGoroutines(t, before)
	// Выходной канал должен быть закрыт.
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("после close(done) выходной канал Square так и не закрылся")
		}
	}
}
