package timeout

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

type res[T any] struct {
	v   T
	err error
	el  time.Duration
}

func run[T any](t *testing.T, ctx context.Context, d time.Duration, op func(context.Context) (T, error)) res[T] {
	t.Helper()
	ch := make(chan res[T], 1)
	start := time.Now()
	go func() {
		v, err := WithTimeout(ctx, d, op)
		ch <- res[T]{v, err, time.Since(start)}
	}()
	select {
	case r := <-ch:
		return r
	case <-time.After(3 * time.Second):
		t.Fatal("WithTimeout не вернулась за 3с")
		return res[T]{}
	}
}

func TestFastOperation(t *testing.T) {
	r := run(t, context.Background(), time.Second, func(ctx context.Context) (string, error) {
		return "готово", nil
	})
	if r.v != "готово" || r.err != nil {
		t.Errorf("WithTimeout = (%q, %v), ожидалось (\"готово\", nil)", r.v, r.err)
	}
}

func TestOperationError(t *testing.T) {
	boom := errors.New("boom")
	r := run(t, context.Background(), time.Second, func(ctx context.Context) (int, error) {
		return 7, boom
	})
	if r.v != 7 || !errors.Is(r.err, boom) {
		t.Errorf("WithTimeout = (%d, %v), ожидалось (7, boom) — результат op возвращается как есть", r.v, r.err)
	}
}

func TestReceivesDerivedContext(t *testing.T) {
	r := run(t, context.Background(), time.Second, func(ctx context.Context) (bool, error) {
		_, has := ctx.Deadline()
		return has, nil
	})
	if !r.v {
		t.Error("op получила контекст без дедлайна — передай ей дочерний контекст с таймаутом")
	}
}

func TestTimeoutIgnoringOp(t *testing.T) {
	// op не смотрит на ctx и спит 500 мс; WithTimeout обязана вернуться через ~30 мс.
	r := run(t, context.Background(), 30*time.Millisecond, func(ctx context.Context) (int, error) {
		time.Sleep(500 * time.Millisecond)
		return 1, nil
	})
	if !errors.Is(r.err, context.DeadlineExceeded) {
		t.Errorf("ошибка = %v, ожидалось context.DeadlineExceeded", r.err)
	}
	if r.v != 0 {
		t.Errorf("при таймауте значение = %d, ожидалось нулевое", r.v)
	}
	if r.el > 300*time.Millisecond {
		t.Errorf("WithTimeout вернулась через %v при таймауте 30мс — не жди op", r.el)
	}
}

func TestParentCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	r := run(t, ctx, time.Hour, func(ctx context.Context) (int, error) {
		<-ctx.Done() // послушная операция
		return 0, ctx.Err()
	})
	if !errors.Is(r.err, context.Canceled) {
		t.Errorf("ошибка = %v, ожидалось context.Canceled", r.err)
	}
	if r.el > time.Second {
		t.Errorf("WithTimeout вернулась через %v после отмены родителя", r.el)
	}
}

func TestNoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		run(t, context.Background(), 5*time.Millisecond, func(ctx context.Context) (int, error) {
			time.Sleep(50 * time.Millisecond)
			return 1, nil
		})
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("горутин %d, было %d — горутины op зависли после таймаута (канал без буфера?)", n, before)
	}
}
