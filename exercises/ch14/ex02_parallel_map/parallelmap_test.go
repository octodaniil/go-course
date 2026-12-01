package parallelmap

import (
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// tracker считает, сколько вызовов f работает одновременно.
type tracker struct {
	cur, max atomic.Int32
}

func (tr *tracker) enter() {
	n := tr.cur.Add(1)
	for {
		m := tr.max.Load()
		if n <= m || tr.max.CompareAndSwap(m, n) {
			return
		}
	}
}

func (tr *tracker) leave() { tr.cur.Add(-1) }

func callMap[T, R any](t *testing.T, in []T, workers int, f func(T) R) []R {
	t.Helper()
	ch := make(chan []R, 1)
	go func() { ch <- Map(in, workers, f) }()
	select {
	case out := <-ch:
		return out
	case <-time.After(5 * time.Second):
		t.Fatal("Map не вернулась за 5с")
		return nil
	}
}

func TestMapOrder(t *testing.T) {
	tests := []struct {
		name    string
		in      []int
		workers int
		want    []string
	}{
		{"три элемента", []int{1, 2, 3}, 2, []string{"1", "4", "9"}},
		{"один воркер", []int{5, 6}, 1, []string{"25", "36"}},
		{"workers = 0", []int{2}, 0, []string{"4"}},
		{"воркеров больше элементов", []int{3, 4}, 10, []string{"9", "16"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := callMap(t, tt.in, tt.workers, func(x int) string { return strconv.Itoa(x * x) })
			if !slices.Equal(got, tt.want) {
				t.Errorf("Map(%v, %d) = %q, ожидалось %q", tt.in, tt.workers, got, tt.want)
			}
		})
	}
}

func TestMapEmpty(t *testing.T) {
	got := callMap(t, []int{}, 4, func(x int) int { return x })
	if len(got) != 0 {
		t.Errorf("Map(пусто) = %v, ожидался пустой срез", got)
	}
}

func TestMapOrderWithRandomDelays(t *testing.T) {
	in := make([]int, 200)
	for i := range in {
		in[i] = i
	}
	// Элементы с меньшим индексом спят дольше — завершаются позже.
	got := callMap(t, in, 16, func(x int) int {
		time.Sleep(time.Duration(200-x) * 20 * time.Microsecond)
		return x * 10
	})
	if len(got) != len(in) {
		t.Fatalf("len(Map) = %d, ожидалось %d", len(got), len(in))
	}
	for i, v := range got {
		if v != i*10 {
			t.Fatalf("out[%d] = %d, ожидалось %d — порядок результатов нарушен", i, v, i*10)
		}
	}
}

func TestMapConcurrencyLimit(t *testing.T) {
	for _, workers := range []int{1, 3, 8} {
		t.Run(strconv.Itoa(workers), func(t *testing.T) {
			var tr tracker
			in := make([]int, 40)
			callMap(t, in, workers, func(x int) int {
				tr.enter()
				defer tr.leave()
				time.Sleep(5 * time.Millisecond)
				return x
			})
			if m := tr.max.Load(); m > int32(workers) {
				t.Errorf("одновременно работало %d вызовов f, а workers = %d", m, workers)
			}
			if workers > 1 && tr.max.Load() < 2 {
				t.Errorf("при workers = %d вызовы f шли строго по одному — нужна параллельность", workers)
			}
		})
	}
}
