package stack

import "testing"

func TestZeroValue(t *testing.T) {
	var s Stack // без конструктора
	if s.Len() != 0 {
		t.Errorf("Len() пустого стека = %d, ожидалось 0", s.Len())
	}
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("Pop() пустого стека = %d, %v; ожидалось 0, false", v, ok)
	}
	if v, ok := s.Peek(); ok || v != 0 {
		t.Errorf("Peek() пустого стека = %d, %v; ожидалось 0, false", v, ok)
	}
	if v, ok := s.Min(); ok || v != 0 {
		t.Errorf("Min() пустого стека = %d, %v; ожидалось 0, false", v, ok)
	}
	s.Push(42)
	if v, ok := s.Peek(); !ok || v != 42 {
		t.Errorf("после Push(42) Peek() = %d, %v; ожидалось 42, true", v, ok)
	}
}

func TestLIFO(t *testing.T) {
	var s Stack
	for i := 1; i <= 5; i++ {
		s.Push(i * 10)
	}
	if s.Len() != 5 {
		t.Fatalf("Len() = %d, ожидалось 5", s.Len())
	}
	for want := 50; want >= 10; want -= 10 {
		if v, ok := s.Peek(); !ok || v != want {
			t.Errorf("Peek() = %d, %v; ожидалось %d, true", v, ok, want)
		}
		if v, ok := s.Pop(); !ok || v != want {
			t.Errorf("Pop() = %d, %v; ожидалось %d, true", v, ok, want)
		}
	}
	if s.Len() != 0 {
		t.Errorf("после снятия всех элементов Len() = %d, ожидалось 0", s.Len())
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop() пустого стека вернул ok = true")
	}
}

func TestMin(t *testing.T) {
	var s Stack
	steps := []struct {
		push    bool
		v       int
		wantMin int
	}{
		{true, 5, 5},
		{true, 7, 5},
		{true, 3, 3},
		{true, 3, 3},
		{true, 8, 3},
		{false, 0, 3}, // сняли 8
		{false, 0, 3}, // сняли 3
		{false, 0, 5}, // сняли 3
		{true, -1, -1},
		{false, 0, 5}, // сняли -1
		{false, 0, 5}, // сняли 7
	}
	for i, st := range steps {
		if st.push {
			s.Push(st.v)
		} else {
			s.Pop()
		}
		if m, ok := s.Min(); !ok || m != st.wantMin {
			t.Fatalf("шаг %d: Min() = %d, %v; ожидалось %d, true", i, m, ok, st.wantMin)
		}
	}
	s.Pop()
	if _, ok := s.Min(); ok {
		t.Error("Min() пустого стека вернул ok = true")
	}
}

func TestValidBrackets(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"()", true},
		{"{[()()]}", true},
		{"f(a[i]) { x }", true},
		{"нет скобок", true},
		{"([)]", false},
		{"((", false},
		{"))", false},
		{"(]", false},
		{"}{", false},
		{"[(){}]{[]}", true},
		{"(((())))", true},
		{"(((()))", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := ValidBrackets(tt.in); got != tt.want {
				t.Errorf("ValidBrackets(%q) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}
