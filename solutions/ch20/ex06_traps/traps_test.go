package traps

import (
	"errors"
	"slices"
	"testing"
)

// safely вызывает f и превращает панику в провал теста, чтобы одна ловушка
// не роняла все остальные проверки.
func safely(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("паника: %v", r)
		}
	}()
	f()
}

func TestPointersTo(t *testing.T) {
	safely(t, func() {
		xs := []int{1, 2, 3}
		ps := PointersTo(xs)
		if len(ps) != 3 {
			t.Fatalf("PointersTo вернула %d указателей, ожидалось 3", len(ps))
		}
		for i, p := range ps {
			*p *= 10
			if xs[i] != (i+1)*10 {
				t.Errorf("после *ps[%d] *= 10 элемент xs[%d] = %d — указатель смотрит не в исходный срез", i, i, xs[i])
			}
		}
	})
}

func TestBirthday(t *testing.T) {
	safely(t, func() {
		users := []User{{"Аня", 20}, {"Боря", 30}}
		Birthday(users)
		if users[0].Age != 21 || users[1].Age != 31 {
			t.Errorf("после Birthday возрасты %d и %d, ожидалось 21 и 31", users[0].Age, users[1].Age)
		}
	})
}

func TestCountWords(t *testing.T) {
	safely(t, func() {
		got := CountWords([]string{"go", "is", "go"})
		if got["go"] != 2 || got["is"] != 1 || len(got) != 2 {
			t.Errorf("CountWords = %v, ожидалось map[go:2 is:1]", got)
		}
		if empty := CountWords(nil); empty == nil {
			t.Errorf("CountWords(nil) должна вернуть пустую, но не nil map (в неё можно писать)")
		}
	})
}

func TestCheckAge(t *testing.T) {
	safely(t, func() {
		if err := CheckAge(30); err != nil {
			t.Errorf("CheckAge(30) = %v (%T), ожидался nil", err, err)
		}
		err := CheckAge(-1)
		var ae *AgeError
		if !errors.As(err, &ae) || ae.Age != -1 {
			t.Errorf("CheckAge(-1) = %v, ожидалась *AgeError{Age: -1}", err)
		}
	})
}

func TestWithSuffix(t *testing.T) {
	safely(t, func() {
		base := make([]string, 2, 10)
		base[0], base[1] = "a", "b"
		x := WithSuffix(base, "x")
		y := WithSuffix(base, "y")
		if !slices.Equal(x, []string{"a", "b", "x"}) {
			t.Errorf("первый результат = %q, ожидалось [a b x] — второй вызов затёр первый?", x)
		}
		if !slices.Equal(y, []string{"a", "b", "y"}) {
			t.Errorf("второй результат = %q, ожидалось [a b y]", y)
		}
		y[0] = "изменено"
		if base[0] != "a" {
			t.Errorf("изменение результата изменило base: %q", base)
		}
	})
}

func TestReverse(t *testing.T) {
	safely(t, func() {
		tests := []struct{ in, want string }{
			{"", ""},
			{"abc", "cba"},
			{"привет", "тевирп"},
			{"Go👍", "👍oG"},
		}
		for _, tt := range tests {
			if got := Reverse(tt.in); got != tt.want {
				t.Errorf("Reverse(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		}
	})
}

func TestTrace(t *testing.T) {
	safely(t, func() {
		got := Trace([]string{"load", "parse", "save"})
		want := []string{"load", "parse", "save", "end:save"}
		if !slices.Equal(got, want) {
			t.Errorf("Trace = %q, ожидалось %q", got, want)
		}
		if got := Trace(nil); !slices.Equal(got, []string{"end:start"}) {
			t.Errorf("Trace(nil) = %q, ожидалось [end:start]", got)
		}
	})
}
