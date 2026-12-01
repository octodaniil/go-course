package safecall

import (
	"errors"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSafeCall(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name      string
		f         func() error
		wantNil   bool
		wantIs    error
		wantMsg   string
		wantPanic bool
	}{
		{"без ошибки", func() error { return nil }, true, nil, "", false},
		{"обычная ошибка", func() error { return errBoom }, false, errBoom, "boom", false},
		{"паника строкой", func() error { panic("ой") }, false, nil, "panic: ой", true},
		{"паника ошибкой", func() error { panic(io.ErrUnexpectedEOF) }, false, io.ErrUnexpectedEOF, "panic: unexpected EOF", true},
		{"паника числом", func() error { panic(42) }, false, nil, "panic: 42", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("паника вышла из SafeCall: %v", r)
					}
				}()
				err = SafeCall(tt.f)
			}()
			if tt.wantNil {
				if err != nil {
					t.Errorf("SafeCall = %v, ожидалось nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("SafeCall = nil, ожидалась ошибка %q", tt.wantMsg)
			}
			if err.Error() != tt.wantMsg {
				t.Errorf("текст ошибки %q, ожидалось %q", err.Error(), tt.wantMsg)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("errors.Is(%v, %v) = false", err, tt.wantIs)
			}
			var pe *PanicError
			if got := errors.As(err, &pe); got != tt.wantPanic {
				t.Errorf("errors.As(err, *PanicError) = %v, ожидалось %v", got, tt.wantPanic)
			}
		})
	}
}

func TestSafeCallRuntimeError(t *testing.T) {
	err := SafeCall(func() error {
		var s []int
		_ = s[5] // выход за границы — паника рантайма
		return nil
	})
	var re runtime.Error
	if !errors.As(err, &re) {
		t.Fatalf("SafeCall(выход за границы) = %v, ожидалась ошибка с runtime.Error внутри", err)
	}
	if !strings.Contains(err.Error(), "index out of range") {
		t.Errorf("текст %q должен содержать %q", err.Error(), "index out of range")
	}
}

func TestSafeGo(t *testing.T) {
	errA := errors.New("a failed")
	fs := []func() error{
		func() error { return nil },
		func() error { return errA },
		func() error { panic("горутина упала") },
		func() error { time.Sleep(10 * time.Millisecond); return nil },
	}

	done := make(chan []error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- nil
			}
		}()
		done <- SafeGo(fs...)
	}()

	var errs []error
	select {
	case errs = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SafeGo не завершился за 2 секунды")
	}
	if len(errs) != len(fs) {
		t.Fatalf("SafeGo вернул %d ошибок, ожидалось %d", len(errs), len(fs))
	}
	if errs[0] != nil || errs[3] != nil {
		t.Errorf("errs[0], errs[3] = %v, %v; ожидалось nil, nil", errs[0], errs[3])
	}
	if !errors.Is(errs[1], errA) {
		t.Errorf("errs[1] = %v, ожидалось %v", errs[1], errA)
	}
	var pe *PanicError
	if !errors.As(errs[2], &pe) || pe.Value != "горутина упала" {
		t.Errorf("errs[2] = %v, ожидалась *PanicError со значением %q", errs[2], "горутина упала")
	}

	if got := SafeGo(); len(got) != 0 {
		t.Errorf("SafeGo() без функций = %v, ожидался пустой срез", got)
	}
}

func TestMustPositive(t *testing.T) {
	if got := MustPositive(5); got != 5 {
		t.Errorf("MustPositive(5) = %d, ожидалось 5", got)
	}
	err := SafeCall(func() error { MustPositive(-1); return nil })
	if err == nil || err.Error() != "panic: MustPositive: -1 is not positive" {
		t.Errorf("MustPositive(-1) должен паниковать с сообщением %q, получено %v",
			"MustPositive: -1 is not positive", err)
	}
}
