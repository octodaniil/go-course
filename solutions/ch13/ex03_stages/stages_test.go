package stages

import (
	"slices"
	"testing"
	"time"
)

func source(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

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
			t.Fatalf("выходной канал не закрылся за 2с (получено %v) — стадия должна закрывать выход", got)
			return nil
		}
	}
}

func square(x int) int      { return x * x }
func isOdd(x int) bool      { return x%2 != 0 }
func isPositive(x int) bool { return x > 0 }

func TestMap(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		f    func(int) int
		want []int
	}{
		{"квадраты", []int{1, 2, 3}, square, []int{1, 4, 9}},
		{"плюс десять", []int{0, -1}, func(x int) int { return x + 10 }, []int{10, 9}},
		{"пустой вход", nil, square, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recvAll(t, Map(source(tt.in...), tt.f))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Map(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		keep func(int) bool
		want []int
	}{
		{"нечётные", []int{1, 2, 3, 4, 5}, isOdd, []int{1, 3, 5}},
		{"положительные", []int{-1, 0, 7, -3, 2}, isPositive, []int{7, 2}},
		{"ничего не прошло", []int{2, 4}, isOdd, nil},
		{"пустой вход", nil, isOdd, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recvAll(t, Filter(source(tt.in...), tt.keep))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Filter(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		in   []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{[]int{-4, 4, 10}, 10},
		{nil, 0},
	}
	for _, tt := range tests {
		res := make(chan int, 1)
		go func() { res <- Sum(source(tt.in...)) }()
		select {
		case got := <-res:
			if got != tt.want {
				t.Errorf("Sum(%v) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("Sum(%v) зависла", tt.in)
		}
	}
}

func TestPipeline(t *testing.T) {
	in := make([]int, 0, 100)
	for i := 1; i <= 100; i++ {
		in = append(in, i)
	}
	// сумма квадратов нечётных чисел 1..100 = 166650
	src := source(in...)
	filtered := Filter(src, isOdd)
	if filtered == nil {
		t.Fatal("Filter вернула nil-канал")
	}
	mapped := Map(filtered, square)
	if mapped == nil {
		t.Fatal("Map вернула nil-канал")
	}
	res := make(chan int, 1)
	go func() { res <- Sum(mapped) }()
	select {
	case got := <-res:
		if got != 166650 {
			t.Errorf("Sum(Map(Filter(1..100, нечётные), квадрат)) = %d, ожидалось 166650", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("конвейер завис")
	}
}
