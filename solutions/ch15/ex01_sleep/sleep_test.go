package sleep

import (
	"context"
	"errors"
	"testing"
	"time"
)

func call(t *testing.T, ctx context.Context, d time.Duration) (time.Duration, error) {
	t.Helper()
	ch := make(chan error, 1)
	start := time.Now()
	go func() { ch <- Sleep(ctx, d) }()
	select {
	case err := <-ch:
		return time.Since(start), err
	case <-time.After(3 * time.Second):
		t.Fatal("Sleep не вернулась за 3с")
		return 0, nil
	}
}

func TestSleepCompletes(t *testing.T) {
	el, err := call(t, context.Background(), 50*time.Millisecond)
	if err != nil {
		t.Errorf("Sleep(Background, 50ms) = %v, ожидалось nil", err)
	}
	if el < 45*time.Millisecond {
		t.Errorf("Sleep(50ms) вернулась через %v — слишком рано", el)
	}
}

func TestSleepZero(t *testing.T) {
	el, err := call(t, context.Background(), 0)
	if err != nil || el > 100*time.Millisecond {
		t.Errorf("Sleep(0) = %v за %v, ожидалось nil сразу", err, el)
	}
}

func TestSleepCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	el, err := call(t, ctx, time.Hour)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Sleep после cancel() = %v, ожидалось context.Canceled", err)
	}
	if el > time.Second {
		t.Errorf("Sleep вернулась через %v после отмены — должна сразу", el)
	}
}

func TestSleepDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	el, err := call(t, ctx, time.Hour)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Sleep с таймаутом 20мс = %v, ожидалось context.DeadlineExceeded", err)
	}
	if el > time.Second {
		t.Errorf("Sleep вернулась через %v, ожидалось ~20мс", el)
	}
}

func TestSleepAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, d := range []time.Duration{0, time.Millisecond, time.Hour} {
		_, err := call(t, ctx, d)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Sleep(отменённый ctx, %v) = %v, ожидалось context.Canceled", d, err)
		}
	}
}
