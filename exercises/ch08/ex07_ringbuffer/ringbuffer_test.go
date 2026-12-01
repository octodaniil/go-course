package ringbuffer

import (
	"slices"
	"testing"
)

func values(t *testing.T, r *RingBuffer, want []int) {
	t.Helper()
	got := r.Values()
	if !slices.Equal(got, want) && !(len(got) == 0 && len(want) == 0) {
		t.Errorf("Values() = %v, ожидалось %v", got, want)
	}
	if r.Len() != len(want) {
		t.Errorf("Len() = %d, ожидалось %d", r.Len(), len(want))
	}
}

func TestNew(t *testing.T) {
	tests := []struct{ in, want int }{{4, 4}, {1, 1}, {0, 1}, {-3, 1}}
	for _, tt := range tests {
		r := New(tt.in)
		if r == nil {
			t.Fatalf("New(%d) вернул nil", tt.in)
		}
		if r.Cap() != tt.want {
			t.Errorf("New(%d).Cap() = %d, ожидалось %d", tt.in, r.Cap(), tt.want)
		}
		values(t, r, nil)
	}
}

func TestFIFO(t *testing.T) {
	r := New(3)
	for _, v := range []int{1, 2, 3} {
		if r.Push(v) {
			t.Errorf("Push(%d) в неполный буфер вернул true", v)
		}
	}
	values(t, r, []int{1, 2, 3})
	if v, ok := r.Peek(); !ok || v != 1 {
		t.Errorf("Peek() = %d, %v; ожидалось 1, true", v, ok)
	}
	for _, want := range []int{1, 2, 3} {
		if v, ok := r.Pop(); !ok || v != want {
			t.Errorf("Pop() = %d, %v; ожидалось %d, true", v, ok, want)
		}
	}
	if v, ok := r.Pop(); ok || v != 0 {
		t.Errorf("Pop() пустого буфера = %d, %v; ожидалось 0, false", v, ok)
	}
	if v, ok := r.Peek(); ok || v != 0 {
		t.Errorf("Peek() пустого буфера = %d, %v; ожидалось 0, false", v, ok)
	}
}

func TestWrapAround(t *testing.T) {
	r := New(4)
	r.Push(1)
	r.Push(2)
	r.Push(3)
	r.Pop()
	r.Push(4)
	r.Push(5) // индекс записи «перешёл» через конец
	values(t, r, []int{2, 3, 4, 5})
	if !r.Push(6) {
		t.Error("Push(6) в полный буфер должен вернуть true (вытеснен самый старый)")
	}
	values(t, r, []int{3, 4, 5, 6})
	for range 10 {
		r.Push(7)
	}
	values(t, r, []int{7, 7, 7, 7})
}

func TestOverwrite(t *testing.T) {
	r := New(3)
	evicted := 0
	for i := 1; i <= 10; i++ {
		if r.Push(i) {
			evicted++
		}
	}
	if evicted != 7 {
		t.Errorf("при 10 Push в буфер ёмкости 3 вытеснено %d элементов, ожидалось 7", evicted)
	}
	values(t, r, []int{8, 9, 10})
	r.Pop()
	r.Push(11)
	values(t, r, []int{9, 10, 11})
}

func TestCapacityOne(t *testing.T) {
	r := New(0)
	r.Push(1)
	if !r.Push(2) {
		t.Error("Push в полный буфер ёмкости 1 должен вернуть true")
	}
	values(t, r, []int{2})
}

func TestValuesIsCopy(t *testing.T) {
	r := New(3)
	r.Push(1)
	r.Push(2)
	vs := r.Values()
	if len(vs) != 2 {
		t.Fatalf("Values() = %v, ожидалось [1 2]", vs)
	}
	vs[0] = 100
	if v, _ := r.Peek(); v != 1 {
		t.Errorf("изменение результата Values() изменило буфер: Peek() = %d", v)
	}
}

func TestNoAllocs(t *testing.T) {
	r := New(8)
	allocs := testing.AllocsPerRun(1000, func() {
		r.Push(1)
		r.Push(2)
		r.Pop()
	})
	if allocs != 0 {
		t.Errorf("Push/Pop выделяют память: %.1f аллокаций на итерацию, ожидалось 0", allocs)
	}
	// Каждая итерация добавляет на один элемент больше, чем извлекает: буфер быстро
	// заполняется, после чего два Push вытесняют старые элементы, а Pop оставляет 7.
	if r.Len() != 7 {
		t.Errorf("после многих итераций Push, Push, Pop в буфере ёмкости 8 должно остаться 7 элементов, Len() = %d", r.Len())
	}
}
