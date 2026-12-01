package recursion

import (
	"slices"
	"testing"
	"time"
)

func TestMemoize(t *testing.T) {
	calls := 0
	square := func(x int) int {
		calls++
		return x * x
	}
	m := Memoize(square)
	if calls != 0 {
		t.Fatalf("Memoize не должна вызывать f заранее")
	}
	inputs := []int{3, 4, 3, 3, 4, 5}
	wants := []int{9, 16, 9, 9, 16, 25}
	for i, x := range inputs {
		if got := m(x); got != wants[i] {
			t.Errorf("m(%d) = %d, ожидалось %d", x, got, wants[i])
		}
	}
	if calls != 3 {
		t.Errorf("f вызвана %d раз, ожидалось 3 (по одному на каждый новый аргумент)", calls)
	}

	// У разных мемоизированных функций — разные кэши.
	m2 := Memoize(func(x int) int { return -x })
	if got := m2(3); got != -3 {
		t.Errorf("второй мемоизатор вернул %d для 3, ожидалось -3 (кэши должны быть раздельными)", got)
	}
}

func TestFib(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0}, {1, 1}, {2, 1}, {10, 55}, {20, 6765},
		{50, 12586269025},
		{90, 2880067194370816120},
	}
	for _, tt := range tests {
		done := make(chan int, 1)
		go func() { done <- Fib(tt.n) }()
		select {
		case got := <-done:
			if got != tt.want {
				t.Errorf("Fib(%d) = %d, ожидалось %d", tt.n, got, tt.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("Fib(%d) считается слишком долго — нужна мемоизация", tt.n)
		}
	}
}

func TestHanoi(t *testing.T) {
	if got := Hanoi(0, "A", "C", "B"); len(got) != 0 {
		t.Errorf("Hanoi(0) = %v, ожидалось пусто", got)
	}
	if got, want := Hanoi(1, "A", "C", "B"), []string{"A->C"}; !slices.Equal(got, want) {
		t.Errorf("Hanoi(1) = %v, ожидалось %v", got, want)
	}
	want2 := []string{"A->B", "A->C", "B->C"}
	if got := Hanoi(2, "A", "C", "B"); !slices.Equal(got, want2) {
		t.Errorf("Hanoi(2) = %v, ожидалось %v", got, want2)
	}
	want3 := []string{"A->C", "A->B", "C->B", "A->C", "B->A", "B->C", "A->C"}
	if got := Hanoi(3, "A", "C", "B"); !slices.Equal(got, want3) {
		t.Errorf("Hanoi(3) = %v, ожидалось %v", got, want3)
	}
	for n := 1; n <= 10; n++ {
		if got := len(Hanoi(n, "A", "C", "B")); got != 1<<n-1 {
			t.Errorf("len(Hanoi(%d)) = %d, ожидалось %d", n, got, 1<<n-1)
		}
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		x    float64
		n    int
		want float64
	}{
		{2, 0, 1},
		{2, 10, 1024},
		{3, 5, 243},
		{2, -2, 0.25},
		{-2, 3, -8},
		{1.5, 2, 2.25},
		{10, -3, 0.001},
	}
	for _, tt := range tests {
		got := Power(tt.x, tt.n)
		if d := got - tt.want; d > 1e-12 || d < -1e-12 {
			t.Errorf("Power(%v, %d) = %v, ожидалось %v", tt.x, tt.n, got, tt.want)
		}
	}
}
