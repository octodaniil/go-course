package waitgroup

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAllWaitsForAll(t *testing.T) {
	var done atomic.Int32
	fns := make([]func(), 5)
	for i := range fns {
		fns[i] = func() {
			time.Sleep(20 * time.Millisecond)
			done.Add(1)
		}
	}
	finished := make(chan struct{})
	go func() {
		RunAll(fns...)
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("RunAll не вернулась за 2 секунды")
	}
	if got := done.Load(); got != 5 {
		t.Errorf("после RunAll завершилось %d функций из 5 — RunAll должна ждать все", got)
	}
}

func TestRunAllIsConcurrent(t *testing.T) {
	const n = 8
	var started atomic.Int32
	allStarted := make(chan struct{})
	var timedOut atomic.Bool
	fns := make([]func(), n)
	for i := range fns {
		fns[i] = func() {
			if started.Add(1) == n {
				close(allStarted)
			}
			// Ждём, пока стартуют все: при последовательном запуске не дождёмся.
			select {
			case <-allStarted:
			case <-time.After(time.Second):
				timedOut.Store(true)
			}
		}
	}
	finished := make(chan struct{})
	go func() {
		RunAll(fns...)
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("RunAll не вернулась за 10 секунд")
	}
	if got := started.Load(); got != n {
		t.Fatalf("запущено %d функций из %d", got, n)
	}
	if timedOut.Load() {
		t.Error("функции выполнялись не одновременно: каждая должна работать в своей горутине")
	}
}

func TestRunAllEmpty(t *testing.T) {
	finished := make(chan struct{})
	go func() {
		RunAll()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("RunAll() без аргументов не должна зависать")
	}
}

func TestParallelSum(t *testing.T) {
	big := make([]int, 1001)
	for i := range big {
		big[i] = i
	}
	tests := []struct {
		name  string
		nums  []int
		parts int
		want  int
	}{
		{"пустой срез", nil, 4, 0},
		{"один кусок", []int{1, 2, 3, 4, 5}, 1, 15},
		{"два куска", []int{1, 2, 3, 4, 5}, 2, 15},
		{"кусков больше, чем элементов", []int{7, 8}, 10, 15},
		{"parts = 0", []int{1, 2, 3}, 0, 6},
		{"отрицательный parts", []int{1, 2, 3}, -3, 6},
		{"отрицательные числа", []int{-5, 10, -5, 3}, 3, 3},
		{"большой срез", big, 7, 500500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelSum(tt.nums, tt.parts); got != tt.want {
				t.Errorf("ParallelSum(len=%d, %d) = %d, ожидалось %d", len(tt.nums), tt.parts, got, tt.want)
			}
		})
	}
}
