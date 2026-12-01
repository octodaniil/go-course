package linkedlist

import (
	"slices"
	"testing"
)

func build(vals ...int) *List {
	l := &List{}
	for _, v := range vals {
		l.PushBack(v)
	}
	return l
}

func checkList(t *testing.T, l *List, want []int) {
	t.Helper()
	if got := l.Values(); !slices.Equal(got, want) && !(len(got) == 0 && len(want) == 0) {
		t.Errorf("Values() = %v, ожидалось %v", got, want)
	}
	if l.Len() != len(want) {
		t.Errorf("Len() = %d, ожидалось %d", l.Len(), len(want))
	}
}

func TestPush(t *testing.T) {
	var l List // нулевое значение
	checkList(t, &l, nil)
	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(1)
	l.PushFront(0)
	checkList(t, &l, []int{0, 1, 2, 3})

	var l2 List
	l2.PushFront(5) // PushFront в пустой список должен выставить и tail
	l2.PushBack(6)
	checkList(t, &l2, []int{5, 6})
}

func TestPopFront(t *testing.T) {
	l := build(1, 2, 3)
	for _, want := range []int{1, 2, 3} {
		v, ok := l.PopFront()
		if !ok || v != want {
			t.Fatalf("PopFront() = %d, %v; ожидалось %d, true", v, ok, want)
		}
	}
	if v, ok := l.PopFront(); ok || v != 0 {
		t.Errorf("PopFront() пустого списка = %d, %v; ожидалось 0, false", v, ok)
	}
	checkList(t, l, nil)
	// После опустошения список должен снова работать — проверяем, что tail сброшен.
	l.PushBack(7)
	l.PushBack(8)
	checkList(t, l, []int{7, 8})
}

func TestContains(t *testing.T) {
	l := build(4, 8, 15)
	for _, v := range []int{4, 8, 15} {
		if !l.Contains(v) {
			t.Errorf("Contains(%d) = false, ожидалось true", v)
		}
	}
	if l.Contains(16) {
		t.Error("Contains(16) = true, ожидалось false")
	}
	var empty List
	if empty.Contains(0) {
		t.Error("Contains(0) у пустого списка = true")
	}
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		remove int
		ok     bool
		want   []int
	}{
		{"из середины", []int{1, 2, 3}, 2, true, []int{1, 3}},
		{"голова", []int{1, 2, 3}, 1, true, []int{2, 3}},
		{"хвост", []int{1, 2, 3}, 3, true, []int{1, 2}},
		{"единственный", []int{5}, 5, true, nil},
		{"только первое вхождение", []int{1, 2, 1, 2}, 2, true, []int{1, 1, 2}},
		{"нет такого", []int{1, 2}, 9, false, []int{1, 2}},
		{"пустой", nil, 1, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := build(tt.start...)
			if ok := l.Remove(tt.remove); ok != tt.ok {
				t.Errorf("Remove(%d) из %v = %v, ожидалось %v", tt.remove, tt.start, ok, tt.ok)
			}
			checkList(t, l, tt.want)
			// tail должен остаться корректным: PushBack после Remove.
			l.PushBack(100)
			checkList(t, l, append(slices.Clone(tt.want), 100))
		})
	}
}

func TestReverse(t *testing.T) {
	tests := [][]int{nil, {1}, {1, 2}, {1, 2, 3, 4, 5}}
	for _, start := range tests {
		l := build(start...)
		l.Reverse()
		want := slices.Clone(start)
		slices.Reverse(want)
		checkList(t, l, want)
		// tail после разворота — бывшая голова.
		l.PushBack(-1)
		checkList(t, l, append(want, -1))
	}
}

func TestReverseKeepsNodes(t *testing.T) {
	l := build(1, 2, 3)
	first := l.head
	l.Reverse()
	if l.tail != first {
		t.Error("Reverse должен переиспользовать узлы: бывшая голова должна стать хвостом")
	}
}
