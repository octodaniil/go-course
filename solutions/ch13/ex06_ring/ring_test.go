package ring

import (
	"runtime"
	"slices"
	"testing"
	"time"
)

func callRing(t *testing.T, n, laps int) []int {
	t.Helper()
	ch := make(chan []int, 1)
	go func() { ch <- Ring(n, laps) }()
	select {
	case got := <-ch:
		return got
	case <-time.After(3 * time.Second):
		t.Fatalf("Ring(%d, %d) не вернулась за 3с (дедлок?)", n, laps)
		return nil
	}
}

func expected(n, laps int) []int {
	var out []int
	for range laps {
		for i := range n {
			out = append(out, i)
		}
	}
	return out
}

func TestRing(t *testing.T) {
	tests := []struct {
		name    string
		n, laps int
	}{
		{"три горутины, два круга", 3, 2},
		{"одна горутина", 1, 3},
		{"два", 2, 1},
		{"большое кольцо", 100, 5},
		{"много кругов", 5, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := callRing(t, tt.n, tt.laps)
			want := expected(tt.n, tt.laps)
			if !slices.Equal(got, want) {
				if len(got) > 20 || len(want) > 20 {
					t.Errorf("Ring(%d, %d): длина %d, ожидалась %d (или порядок неверен)", tt.n, tt.laps, len(got), len(want))
				} else {
					t.Errorf("Ring(%d, %d) = %v, ожидалось %v", tt.n, tt.laps, got, want)
				}
			}
		})
	}
}

func TestRingZero(t *testing.T) {
	for _, c := range [][2]int{{4, 0}, {0, 3}, {-1, 2}} {
		if got := callRing(t, c[0], c[1]); len(got) != 0 {
			t.Errorf("Ring(%d, %d) = %v, ожидался пустой результат", c[0], c[1], got)
		}
	}
}

func TestRingNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	got := callRing(t, 50, 3)
	if len(got) != 150 {
		t.Fatalf("Ring(50, 3) вернула %d элементов, ожидалось 150", len(got))
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("после Ring горутин %d, было %d — горутины кольца не завершились", n, before)
	}
}
