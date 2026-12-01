package merge

import (
	"slices"
	"testing"
	"time"
)

func from[T any](vals ...T) <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func recvAll[T any](t *testing.T, ch <-chan T) []T {
	t.Helper()
	if ch == nil {
		t.Fatal("Merge вернула nil-канал")
	}
	var got []T
	deadline := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-deadline:
			t.Fatalf("выход Merge не закрылся за 2с (получено %d значений)", len(got))
			return nil
		}
	}
}

func TestMergeInts(t *testing.T) {
	got := recvAll(t, Merge(from(1, 2, 3), from(10, 20), from[int](), from(100)))
	slices.Sort(got)
	want := []int{1, 2, 3, 10, 20, 100}
	if !slices.Equal(got, want) {
		t.Errorf("Merge(...) после сортировки = %v, ожидалось %v", got, want)
	}
}

func TestMergeStrings(t *testing.T) {
	got := recvAll(t, Merge(from("b", "a"), from("c")))
	slices.Sort(got)
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Merge строк = %q, ожидалось [a b c]", got)
	}
}

func TestMergeNoInputs(t *testing.T) {
	got := recvAll(t, Merge[int]())
	if len(got) != 0 {
		t.Errorf("Merge() без входов дала %v", got)
	}
}

func TestMergeSingle(t *testing.T) {
	got := recvAll(t, Merge(from(5, 6, 7)))
	if !slices.Equal(got, []int{5, 6, 7}) {
		t.Errorf("Merge(одного канала) = %v, ожидалось [5 6 7] в исходном порядке", got)
	}
}

func TestMergeSlowInputDoesNotBlock(t *testing.T) {
	slow := make(chan int)
	fast := make(chan int, 1)
	fast <- 42
	close(fast)
	out := Merge[int](slow, fast)
	if out == nil {
		t.Fatal("Merge вернула nil-канал")
	}
	select {
	case v := <-out:
		if v != 42 {
			t.Errorf("первое значение = %d, ожидалось 42 из быстрого канала", v)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("значение из быстрого канала не пришло: медленный вход блокирует остальные")
	}
	// Выход не должен закрыться, пока slow открыт.
	select {
	case v, ok := <-out:
		if !ok {
			t.Fatal("выход закрылся, хотя медленный вход ещё открыт")
		}
		t.Fatalf("неожиданное значение %d", v)
	case <-time.After(50 * time.Millisecond):
	}
	close(slow)
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("после закрытия всех входов пришло лишнее значение")
		}
	case <-time.After(time.Second):
		t.Fatal("выход не закрылся после закрытия всех входов")
	}
}

func TestMergeMany(t *testing.T) {
	var ins []<-chan int
	want := 0
	for i := range 100 {
		vals := make([]int, i%7)
		for j := range vals {
			vals[j] = 1
		}
		want += len(vals)
		ins = append(ins, from(vals...))
	}
	got := recvAll(t, Merge(ins...))
	if len(got) != want {
		t.Errorf("Merge 100 каналов дала %d значений, ожидалось %d", len(got), want)
	}
}
