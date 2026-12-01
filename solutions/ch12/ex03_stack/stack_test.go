package stack

import (
	"reflect"
	"testing"
)

func TestStack(t *testing.T) {
	var s Stack[int] // нулевое значение должно работать
	if _, ok := s.Pop(); ok {
		t.Errorf("Pop из пустого стека должен вернуть false")
	}
	if _, ok := s.Peek(); ok {
		t.Errorf("Peek пустого стека должен вернуть false")
	}
	s.Push(1)
	s.Push(2, 3)
	if s.Len() != 3 {
		t.Errorf("Len() = %d, ожидалось 3", s.Len())
	}
	if v, ok := s.Peek(); v != 3 || !ok {
		t.Errorf("Peek() = (%d, %v), ожидалось (3, true)", v, ok)
	}
	var got []int
	for {
		v, ok := s.Pop()
		if !ok {
			break
		}
		got = append(got, v)
		if len(got) > 10 {
			t.Fatal("Pop не останавливается")
		}
	}
	if !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Errorf("порядок Pop = %v, ожидалось [3 2 1]", got)
	}
	if s.Len() != 0 {
		t.Errorf("после опустошения Len() = %d", s.Len())
	}

	var ss Stack[string]
	ss.Push("a")
	if v, ok := ss.Pop(); v != "a" || !ok {
		t.Errorf("Stack[string].Pop() = (%q, %v)", v, ok)
	}
	if v, ok := ss.Pop(); v != "" || ok {
		t.Errorf("Pop пустого Stack[string] = (%q, %v), ожидалось (\"\", false)", v, ok)
	}
}

func TestQueue(t *testing.T) {
	var q Queue[string]
	if _, ok := q.Dequeue(); ok {
		t.Errorf("Dequeue из пустой очереди должен вернуть false")
	}
	for _, s := range []string{"a", "b", "c"} {
		q.Enqueue(s)
	}
	if v, ok := q.Dequeue(); v != "a" || !ok {
		t.Errorf("Dequeue() = (%q, %v), ожидалось (a, true)", v, ok)
	}
	q.Enqueue("d")
	if q.Len() != 3 {
		t.Errorf("Len() = %d, ожидалось 3", q.Len())
	}
	var got []string
	for q.Len() > 0 && len(got) < 10 {
		v, _ := q.Dequeue()
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, []string{"b", "c", "d"}) {
		t.Errorf("порядок Dequeue = %v, ожидалось [b c d]", got)
	}
}

func TestQueueManyOps(t *testing.T) {
	// Чередуем операции, чтобы проверить «заворачивание» кольцевого буфера.
	var q Queue[int]
	next, expect := 0, 0
	for round := 0; round < 100; round++ {
		for i := 0; i < 3; i++ {
			q.Enqueue(next)
			next++
		}
		for i := 0; i < 2; i++ {
			v, ok := q.Dequeue()
			if !ok || v != expect {
				t.Fatalf("раунд %d: Dequeue() = (%d, %v), ожидалось (%d, true)", round, v, ok, expect)
			}
			expect++
		}
	}
	if q.Len() != 100 {
		t.Errorf("Len() = %d, ожидалось 100", q.Len())
	}
}

func TestReverse(t *testing.T) {
	if got := Reverse([]int{1, 2, 3}); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Errorf("Reverse([1 2 3]) = %v", got)
	}
	if got := Reverse([]string{"x"}); !reflect.DeepEqual(got, []string{"x"}) {
		t.Errorf("Reverse([x]) = %v", got)
	}
	if got := Reverse([]int{}); len(got) != 0 {
		t.Errorf("Reverse([]) = %v", got)
	}
}

func TestBalanced(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true}, {"()", true}, {"([]{})", true}, {"f(a[1], {b: 2})", true},
		{"(", false}, {")", false}, {"(]", false}, {"([)]", false}, {"{{}", false},
	}
	for _, tt := range tests {
		if got := Balanced(tt.in); got != tt.want {
			t.Errorf("Balanced(%q) = %v, ожидалось %v", tt.in, got, tt.want)
		}
	}
}
