package iterators

import (
	"iter"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// collect — slices.Collect с защитой от бесконечного цикла: берёт не больше
// limit значений, а превышение считает ошибкой.
func collect[T any](t *testing.T, seq iter.Seq[T], limit int) []T {
	t.Helper()
	var out []T
	for v := range seq {
		out = append(out, v)
		if len(out) > limit {
			t.Errorf("последовательность выдала больше %d значений — не бесконечна ли она?", limit)
			break
		}
	}
	return out
}

// withTimeout падает, если f не завершилась быстро (защита от зависаний).
// f выполняется в отдельной горутине, поэтому внутри неё используем только
// t.Error/t.Errorf (t.Fatal можно вызывать лишь из горутины теста).
func withTimeout(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("итератор не завершился за 2 секунды (бесконечный цикл?)")
	}
}

func TestCountFibonacci(t *testing.T) {
	withTimeout(t, func() {
		if got := collect(t, Take(Count(5), 4), 10); !reflect.DeepEqual(got, []int{5, 6, 7, 8}) {
			t.Errorf("Take(Count(5), 4) = %v, ожидалось [5 6 7 8]", got)
		}
		if got := collect(t, Take(Fibonacci(), 10), 20); !reflect.DeepEqual(got, []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}) {
			t.Errorf("Take(Fibonacci(), 10) = %v", got)
		}
		// break в цикле по бесконечной последовательности.
		sum := 0
		for n := range Count(1) {
			if n > 100 {
				break
			}
			sum += n
		}
		if sum != 5050 {
			t.Errorf("сумма 1..100 через Count = %d, ожидалось 5050", sum)
		}
	})
}

func TestTake(t *testing.T) {
	withTimeout(t, func() {
		src := slices.Values([]string{"a", "b", "c"})
		tests := []struct {
			n    int
			want []string
		}{
			{0, nil}, {-1, nil}, {2, []string{"a", "b"}}, {3, []string{"a", "b", "c"}}, {10, []string{"a", "b", "c"}},
		}
		for _, tt := range tests {
			if got := collect(t, Take(src, tt.n), 20); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Take(%d) = %v, ожидалось %v", tt.n, got, tt.want)
			}
		}
		// Take должен брать из источника ровно n значений, не больше.
		pulled := 0
		counting := func(yield func(int) bool) {
			for i := 0; ; i++ {
				pulled++
				if !yield(i) {
					return
				}
			}
		}
		collect(t, Take(counting, 3), 10)
		if pulled != 3 {
			t.Errorf("Take(_, 3) вытянул из источника %d значений, ожидалось 3 (ленивость)", pulled)
		}
	})
}

func TestPipeline(t *testing.T) {
	withTimeout(t, func() {
		// Квадраты нечётных чисел, первые пять: ленивый конвейер над бесконечным источником.
		odd := Filter(Count(1), func(n int) bool { return n%2 == 1 })
		squares := Map(odd, func(n int) int { return n * n })
		if got := collect(t, Take(squares, 5), 10); !reflect.DeepEqual(got, []int{1, 9, 25, 49, 81}) {
			t.Errorf("конвейер = %v, ожидалось [1 9 25 49 81]", got)
		}
		words := Map(slices.Values([]string{"go", "is", "fun"}), strings.ToUpper)
		if got := collect(t, words, 10); !reflect.DeepEqual(got, []string{"GO", "IS", "FUN"}) {
			t.Errorf("Map(ToUpper) = %v", got)
		}
	})
}

func TestEnumerate(t *testing.T) {
	withTimeout(t, func() {
		var got []string
		for i, s := range Enumerate(slices.Values([]string{"a", "b", "c"})) {
			got = append(got, strings.Repeat(s, i+1))
			if i > 10 {
				t.Error("слишком много элементов")
				break
			}
		}
		if !reflect.DeepEqual(got, []string{"a", "bb", "ccc"}) {
			t.Errorf("Enumerate = %v, ожидалось [a bb ccc]", got)
		}
		for i := range Enumerate(Count(0)) {
			if i == 3 {
				break
			}
		}
	})
}

func TestChunk(t *testing.T) {
	withTimeout(t, func() {
		got := collect(t, Chunk(slices.Values([]int{1, 2, 3, 4, 5}), 2), 10)
		if !reflect.DeepEqual(got, [][]int{{1, 2}, {3, 4}, {5}}) {
			t.Errorf("Chunk(5 элементов, 2) = %v, ожидалось [[1 2] [3 4] [5]]", got)
		}
		got = collect(t, Chunk(slices.Values([]int{1, 2, 3, 4}), 2), 10)
		if !reflect.DeepEqual(got, [][]int{{1, 2}, {3, 4}}) {
			t.Errorf("Chunk(4 элемента, 2) = %v, ожидалось [[1 2] [3 4]]", got)
		}
		if got := collect(t, Chunk(slices.Values([]int{1}), 0), 10); len(got) != 0 {
			t.Errorf("Chunk(size=0) = %v, ожидалось пусто", got)
		}
		got = collect(t, Take(Chunk(Count(0), 3), 2), 10)
		if !reflect.DeepEqual(got, [][]int{{0, 1, 2}, {3, 4, 5}}) {
			t.Errorf("Chunk бесконечной последовательности = %v", got)
		}
	})
}

func TestZip(t *testing.T) {
	withTimeout(t, func() {
		var keys []string
		var vals []int
		for k, v := range Zip(slices.Values([]string{"a", "b", "c"}), Count(1)) {
			keys = append(keys, k)
			vals = append(vals, v)
			if len(keys) > 10 {
				t.Error("Zip не останавливается")
				break
			}
		}
		if !reflect.DeepEqual(keys, []string{"a", "b", "c"}) || !reflect.DeepEqual(vals, []int{1, 2, 3}) {
			t.Errorf("Zip = %v / %v, ожидалось [a b c] / [1 2 3]", keys, vals)
		}
		n := 0
		for range Zip(Count(0), slices.Values([]int{7, 8})) {
			n++
			if n > 10 {
				t.Error("Zip не останавливается на более короткой последовательности")
				break
			}
		}
		if n != 2 {
			t.Errorf("Zip с короткой второй последовательностью дал %d пар, ожидалось 2", n)
		}
	})
}
