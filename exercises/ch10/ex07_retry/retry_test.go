package retry

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
)

type netErr struct{ temp bool }

func (e netErr) Error() string   { return fmt.Sprintf("net error (temp=%v)", e.temp) }
func (e netErr) Temporary() bool { return e.temp }

func TestTempError(t *testing.T) {
	err := Temporary(io.ErrUnexpectedEOF)
	if err == nil || err.Error() != "temporary: unexpected EOF" {
		t.Errorf("Temporary(io.ErrUnexpectedEOF) = %v, ожидалось %q", err, "temporary: unexpected EOF")
	}
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("errors.Is(Temporary(e), e) = false: нужен Unwrap")
	}
	if Temporary(nil) != nil {
		t.Errorf("Temporary(nil) должен вернуть nil")
	}
}

func TestIsTemporary(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"обычная", io.EOF, false},
		{"TempError", Temporary(io.EOF), true},
		{"обёрнутая TempError", fmt.Errorf("ctx: %w", Temporary(io.EOF)), true},
		{"чужой тип, временная", netErr{temp: true}, true},
		{"чужой тип, постоянная", netErr{temp: false}, false},
		{"чужой тип внутри обёртки", fmt.Errorf("dial: %w", netErr{temp: true}), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTemporary(tt.err); got != tt.want {
				t.Errorf("IsTemporary(%v) = %v, ожидалось %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestRetry(t *testing.T) {
	errDB := errors.New("db is down")
	errAuth := errors.New("bad password")

	t.Run("успех со второй попытки", func(t *testing.T) {
		var slept []int
		calls := 0
		err := Retry(5, func(a int) { slept = append(slept, a) }, func(a int) error {
			calls++
			if a < 2 {
				return Temporary(errDB)
			}
			return nil
		})
		if err != nil || calls != 2 {
			t.Errorf("Retry = %v, вызовов %d; ожидалось nil и 2", err, calls)
		}
		if !reflect.DeepEqual(slept, []int{1}) {
			t.Errorf("sleep вызван с %v, ожидалось [1]", slept)
		}
	})

	t.Run("постоянная ошибка — без повторов", func(t *testing.T) {
		calls := 0
		err := Retry(5, nil, func(a int) error {
			calls++
			if a == 1 {
				return Temporary(errDB)
			}
			return errAuth
		})
		if calls != 2 {
			t.Errorf("вызовов %d, ожидалось 2", calls)
		}
		if err == nil || err.Error() != "attempt 2: bad password" {
			t.Errorf("Retry = %v, ожидалось %q", err, "attempt 2: bad password")
		}
		if !errors.Is(err, errAuth) {
			t.Errorf("errors.Is(err, errAuth) = false")
		}
	})

	t.Run("все попытки неудачны", func(t *testing.T) {
		var slept []int
		calls := 0
		err := Retry(3, func(a int) { slept = append(slept, a) }, func(a int) error {
			calls++
			return Temporary(fmt.Errorf("try %d: %w", a, errDB))
		})
		if calls != 3 {
			t.Errorf("вызовов %d, ожидалось 3", calls)
		}
		if !reflect.DeepEqual(slept, []int{1, 2}) {
			t.Errorf("sleep вызван с %v, ожидалось [1 2] (после последней попытки не спим)", slept)
		}
		want := "all 3 attempts failed: temporary: try 1: db is down\ntemporary: try 2: db is down\ntemporary: try 3: db is down"
		if err == nil || err.Error() != want {
			t.Errorf("Retry = %q, ожидалось %q", err, want)
		}
		if !errors.Is(err, errDB) {
			t.Errorf("errors.Is(err, errDB) = false")
		}
		if !IsTemporary(err) {
			t.Errorf("итоговая ошибка содержит временные — IsTemporary должен вернуть true")
		}
	})

	t.Run("неверное число попыток", func(t *testing.T) {
		calls := 0
		err := Retry(0, nil, func(int) error { calls++; return nil })
		if !errors.Is(err, ErrInvalidAttempts) || calls != 0 {
			t.Errorf("Retry(0) = %v, вызовов %d; ожидалось ErrInvalidAttempts и 0", err, calls)
		}
	})
}
