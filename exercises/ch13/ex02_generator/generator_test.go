package generator

import (
	"slices"
	"testing"
	"time"
)

// recvAll читает канал до закрытия, но не дольше timeout.
func recvAll[T any](t *testing.T, ch <-chan T, timeout time.Duration) []T {
	t.Helper()
	if ch == nil {
		t.Fatal("функция вернула nil-канал")
	}
	var got []T
	deadline := time.After(timeout)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-deadline:
			t.Fatalf("канал не закрылся за %v (получено %d значений) — генератор должен закрывать канал", timeout, len(got))
			return nil
		}
	}
}

func TestRange(t *testing.T) {
	tests := []struct {
		name       string
		start, end int
		want       []int
	}{
		{"обычный", 2, 5, []int{2, 3, 4}},
		{"с нуля", 0, 3, []int{0, 1, 2}},
		{"отрицательные", -2, 1, []int{-2, -1, 0}},
		{"пустой", 3, 3, nil},
		{"start > end", 5, 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recvAll(t, Range(tt.start, tt.end), time.Second)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Range(%d, %d) дал %v, ожидалось %v", tt.start, tt.end, got, tt.want)
			}
		})
	}
}

func TestRangeIsLazy(t *testing.T) {
	// Генератор должен вернуть канал сразу, а не после отправки всех значений
	// (отправить миллион значений в небуферизованный канал без читателя нельзя).
	done := make(chan (<-chan int), 1)
	go func() { done <- Range(0, 1_000_000) }()
	select {
	case ch := <-done:
		if ch == nil {
			t.Fatal("Range вернула nil-канал")
		}
		if v := <-ch; v != 0 {
			t.Errorf("первое значение Range(0, 1000000) = %d, ожидалось 0", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Range не вернула канал сразу — отправка должна идти в отдельной горутине")
	}
}

func TestRepeat(t *testing.T) {
	got := recvAll(t, Repeat("go", 3), time.Second)
	if !slices.Equal(got, []string{"go", "go", "go"}) {
		t.Errorf("Repeat(\"go\", 3) дал %q, ожидалось [go go go]", got)
	}
	got = recvAll(t, Repeat("x", 0), time.Second)
	if len(got) != 0 {
		t.Errorf("Repeat(\"x\", 0) дал %q, ожидался пустой результат", got)
	}
}

func TestCollect(t *testing.T) {
	tests := []struct {
		name string
		in   []int
	}{
		{"несколько", []int{5, 1, 4}},
		{"один", []int{42}},
		{"пусто", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := make(chan int, len(tt.in))
			for _, v := range tt.in {
				ch <- v
			}
			close(ch)
			res := make(chan []int, 1)
			go func() { res <- Collect(ch) }()
			select {
			case got := <-res:
				if !slices.Equal(got, tt.in) {
					t.Errorf("Collect дал %v, ожидалось %v", got, tt.in)
				}
			case <-time.After(time.Second):
				t.Fatal("Collect зависла")
			}
		})
	}
}
