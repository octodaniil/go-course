package safecall

import (
	"slices"
	"strings"
	"testing"
)

func TestSafeCall(t *testing.T) {
	t.Run("без паники", func(t *testing.T) {
		called := false
		err := SafeCall(func() { called = true })
		if err != nil {
			t.Errorf("SafeCall(обычная функция) = %v, ожидалось nil", err)
		}
		if !called {
			t.Errorf("SafeCall не вызвала переданную функцию")
		}
	})
	t.Run("паника со строкой", func(t *testing.T) {
		err := SafeCall(func() { panic("всё сломалось") })
		if err == nil {
			t.Fatalf("SafeCall(паникующая функция) = nil, ожидалась ошибка")
		}
		if want := "паника: всё сломалось"; err.Error() != want {
			t.Errorf("err.Error() = %q, ожидалось %q", err.Error(), want)
		}
	})
	t.Run("паника с числом", func(t *testing.T) {
		err := SafeCall(func() { panic(42) })
		if err == nil || err.Error() != "паника: 42" {
			t.Errorf("SafeCall(panic(42)) = %v, ожидалось \"паника: 42\"", err)
		}
	})
	t.Run("ошибка времени выполнения", func(t *testing.T) {
		err := SafeCall(func() {
			var xs []int
			_ = xs[5]
		})
		if err == nil || !strings.HasPrefix(err.Error(), "паника: runtime error: index out of range") {
			t.Errorf("SafeCall(выход за границы) = %v, ожидалась ошибка про index out of range", err)
		}
	})
}

func TestSafeDiv(t *testing.T) {
	q, err := SafeDiv(7, 2)
	if q != 3 || err != nil {
		t.Errorf("SafeDiv(7, 2) = (%d, %v), ожидалось (3, nil)", q, err)
	}
	q, err = SafeDiv(1, 0)
	if q != 0 || err == nil {
		t.Errorf("SafeDiv(1, 0) = (%d, %v), ожидалось (0, ошибка)", q, err)
	}
	if err != nil && !strings.Contains(err.Error(), "divide by zero") {
		t.Errorf("SafeDiv(1, 0): текст ошибки %q должен содержать \"divide by zero\"", err)
	}
}

func TestTrace(t *testing.T) {
	var log []string
	inner := func() {
		defer Trace(&log, "inner")()
		log = append(log, "работа inner")
	}
	outer := func() {
		defer Trace(&log, "outer")()
		inner()
		log = append(log, "работа outer")
	}
	outer()
	want := []string{
		"вход: outer",
		"вход: inner",
		"работа inner",
		"выход: inner",
		"работа outer",
		"выход: outer",
	}
	if !slices.Equal(log, want) {
		t.Errorf("журнал:\n  %q\nожидалось:\n  %q", log, want)
	}
}

func TestDeferOrder(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, nil},
		{1, []int{0}},
		{4, []int{3, 2, 1, 0}},
	}
	for _, tt := range tests {
		if got := DeferOrder(tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("DeferOrder(%d) = %v, ожидалось %v", tt.n, got, tt.want)
		}
	}
}

func TestDoubleOnReturn(t *testing.T) {
	if got := DoubleOnReturn(21); got != 42 {
		t.Errorf("DoubleOnReturn(21) = %d, ожидалось 42", got)
	}
	if got := DoubleOnReturn(-5); got != -10 {
		t.Errorf("DoubleOnReturn(-5) = %d, ожидалось -10", got)
	}
}
