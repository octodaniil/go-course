package linkedlist

import (
	"reflect"
	"slices"
	"strconv"
	"testing"
)

func TestPushPop(t *testing.T) {
	var l List[int]
	if _, ok := l.PopFront(); ok || l.Len() != 0 {
		t.Errorf("пустой список: PopFront должен вернуть false, Len — 0")
	}
	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(1)
	if l.Len() != 3 {
		t.Errorf("Len() = %d, ожидалось 3", l.Len())
	}
	if got := slices.Collect(l.Values()); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Values() = %v, ожидалось [1 2 3]", got)
	}
	if v, ok := l.PopFront(); v != 1 || !ok {
		t.Errorf("PopFront() = (%d, %v), ожидалось (1, true)", v, ok)
	}
	l.PopFront()
	l.PopFront()
	if l.Len() != 0 {
		t.Errorf("после трёх PopFront Len() = %d", l.Len())
	}
	if got := slices.Collect(l.Backward()); len(got) != 0 {
		t.Errorf("Backward() пустого списка = %v", got)
	}
	// Список снова работает после опустошения.
	l.PushFront(9)
	if got := slices.Collect(l.Backward()); !reflect.DeepEqual(got, []int{9}) {
		t.Errorf("после опустошения и PushFront(9): Backward() = %v, ожидалось [9]", got)
	}
}

func TestIterators(t *testing.T) {
	l := FromSlice([]string{"a", "b", "c", "d"})
	if l == nil {
		t.Fatal("FromSlice вернул nil")
	}
	var idx []int
	var vals []string
	for i, v := range l.All() {
		idx = append(idx, i)
		vals = append(vals, v)
	}
	if !reflect.DeepEqual(idx, []int{0, 1, 2, 3}) || !reflect.DeepEqual(vals, []string{"a", "b", "c", "d"}) {
		t.Errorf("All(): индексы %v, значения %v", idx, vals)
	}
	if got := slices.Collect(l.Backward()); !reflect.DeepEqual(got, []string{"d", "c", "b", "a"}) {
		t.Errorf("Backward() = %v, ожидалось [d c b a]", got)
	}
}

func TestEarlyBreak(t *testing.T) {
	l := FromSlice([]int{10, 20, 30, 40})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("паника при break: %v (итератор должен остановиться, когда yield вернул false)", r)
		}
	}()
	var got []int
	for _, v := range l.All() {
		if v > 20 {
			break
		}
		got = append(got, v)
	}
	for v := range l.Values() {
		got = append(got, v)
		break
	}
	for v := range l.Backward() {
		got = append(got, v)
		break
	}
	if !reflect.DeepEqual(got, []int{10, 20, 10, 40}) {
		t.Errorf("получено %v, ожидалось [10 20 10 40]", got)
	}
}

func TestFindMap(t *testing.T) {
	l := FromSlice([]string{"x", "y", "x"})
	if i := Find(l, "x"); i != 0 {
		t.Errorf(`Find("x") = %d, ожидалось 0`, i)
	}
	if i := Find(l, "y"); i != 1 {
		t.Errorf(`Find("y") = %d, ожидалось 1`, i)
	}
	if i := Find(l, "z"); i != -1 {
		t.Errorf(`Find("z") = %d, ожидалось -1`, i)
	}

	nums := FromSlice([]int{1, 22, 333})
	strs := Map(nums, strconv.Itoa)
	if strs == nil {
		t.Fatal("Map вернул nil")
	}
	lens := Map(strs, func(s string) int { return len(s) })
	if got := slices.Collect(lens.Values()); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Map(Map(...)) = %v, ожидалось [1 2 3]", got)
	}
	if nums.Len() != 3 {
		t.Errorf("Map не должен менять исходный список")
	}
}
