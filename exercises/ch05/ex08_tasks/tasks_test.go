package tasks

import (
	"fmt"
	"slices"
	"testing"
)

func TestSortByPriority(t *testing.T) {
	tests := []struct {
		name string
		in   []Task
		want []Task
	}{
		{"пример", []Task{{"a", 1}, {"b", 3}, {"c", 1}, {"d", 3}},
			[]Task{{"b", 3}, {"d", 3}, {"a", 1}, {"c", 1}}},
		{"пусто", []Task{}, []Task{}},
		{"один", []Task{{"a", 5}}, []Task{{"a", 5}}},
		{"уже по убыванию", []Task{{"a", 3}, {"b", 2}, {"c", 1}}, []Task{{"a", 3}, {"b", 2}, {"c", 1}}},
	}
	// Большой тест на стабильность: 40 задач с двумя приоритетами.
	var big, bigWant []Task
	for i := range 40 {
		big = append(big, Task{fmt.Sprint("t", i), i % 2})
	}
	for i := 1; i < 40; i += 2 {
		bigWant = append(bigWant, Task{fmt.Sprint("t", i), 1})
	}
	for i := 0; i < 40; i += 2 {
		bigWant = append(bigWant, Task{fmt.Sprint("t", i), 0})
	}
	tests = append(tests, struct {
		name string
		in   []Task
		want []Task
	}{"стабильность на 40 задачах", big, bigWant})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Clone(tt.in)
			SortByPriority(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("SortByPriority(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestHead(t *testing.T) {
	base := []Task{{"a", 1}, {"b", 2}, {"c", 3}}
	tests := []struct {
		n    int
		want []Task
	}{
		{2, []Task{{"a", 1}, {"b", 2}}},
		{3, base},
		{10, base},
		{0, []Task{}},
		{-1, []Task{}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint("n=", tt.n), func(t *testing.T) {
			tasks := slices.Clone(base)
			got := Head(tasks, tt.n)
			if !slices.Equal(got, tt.want) || (got == nil && tt.n > 0) {
				t.Errorf("Head(%v, %d) = %v, ожидалось %v", base, tt.n, got, tt.want)
			}
			if cap(got) != len(got) {
				t.Errorf("Head(..., %d): cap = %d, ожидалось cap == len == %d", tt.n, cap(got), len(got))
			}
			_ = append(got, Task{"x", 0})
			if !slices.Equal(tasks, base) {
				t.Errorf("append к результату Head испортил исходный срез: %v", tasks)
			}
		})
	}
	t.Run("без копирования", func(t *testing.T) {
		tasks := slices.Clone(base)
		h := Head(tasks, 2)
		if len(h) != 2 {
			t.Fatalf("Head(..., 2) вернул %d задач, ожидалось 2", len(h))
		}
		h[0].Name = "changed"
		if tasks[0].Name != "changed" {
			t.Errorf("Head должен возвращать окно в исходный срез, а не копию")
		}
	})
}

func TestMerge(t *testing.T) {
	g1 := []Task{{"a", 1}}
	g2 := make([]Task, 2, 10)
	g2[0], g2[1] = Task{"b", 2}, Task{"c", 3}
	got := Merge(g1, nil, g2)
	want := []Task{{"a", 1}, {"b", 2}, {"c", 3}}
	if !slices.Equal(got, want) {
		t.Fatalf("Merge = %v, ожидалось %v", got, want)
	}
	if cap(got) != len(got) {
		t.Errorf("Merge: cap = %d, ожидалось %d", cap(got), len(got))
	}
	got[0].Name, got[1].Name = "x", "y"
	if g1[0].Name != "a" || g2[0].Name != "b" {
		t.Errorf("результат Merge делит память с аргументами: g1=%v g2=%v", g1, g2)
	}
	if empty := Merge(); len(empty) != 0 {
		t.Errorf("Merge() = %v, ожидался пустой срез", empty)
	}
	if empty := Merge(nil, []Task{}); len(empty) != 0 {
		t.Errorf("Merge(nil, []) = %v, ожидался пустой срез", empty)
	}
}

func TestKey(t *testing.T) {
	id := make([]byte, 16)
	for i := range id {
		id[i] = byte(i + 1)
	}
	k, ok := Key(id)
	if !ok {
		t.Fatalf("Key(16 байт) вернул ok=false")
	}
	if !slices.Equal(k[:], id) {
		t.Errorf("Key(%v) = %v, ожидались те же байты", id, k)
	}
	id[0] = 99
	if k[0] != 1 {
		t.Errorf("Key должен возвращать копию: после изменения id ключ стал %v", k)
	}
	m := map[[16]byte]string{k: "задача"}
	k2, _ := Key(append([]byte{1}, id[1:]...))
	if m[k2] != "задача" {
		t.Errorf("одинаковые идентификаторы должны давать одинаковый ключ")
	}
	for _, n := range []int{0, 15, 17} {
		t.Run(fmt.Sprint("длина ", n), func(t *testing.T) {
			k, ok := Key(make([]byte, n))
			if ok || k != [16]byte{} {
				t.Errorf("Key(%d байт) = %v, %v; ожидалось нулевой массив, false", n, k, ok)
			}
		})
	}
}
