package retry

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errFlaky = errors.New("временный сбой")

func call(t *testing.T, ctx context.Context, p Policy, op func(context.Context) error) error {
	t.Helper()
	ch := make(chan error, 1)
	go func() { ch <- Retry(ctx, p, op) }()
	select {
	case err := <-ch:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("Retry не вернулась за 3с")
		return nil
	}
}

func TestSuccessFirstTry(t *testing.T) {
	calls := 0
	err := call(t, context.Background(), Policy{Attempts: 3, BaseDelay: time.Millisecond}, func(context.Context) error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Errorf("Retry = %v после %d вызовов, ожидалось nil после 1", err, calls)
	}
}

func TestSuccessAfterFailures(t *testing.T) {
	calls := 0
	err := call(t, context.Background(), Policy{Attempts: 5, BaseDelay: time.Millisecond}, func(context.Context) error {
		calls++
		if calls < 3 {
			return errFlaky
		}
		return nil
	})
	if err != nil {
		t.Errorf("Retry = %v, ожидалось nil (успех с третьей попытки)", err)
	}
	if calls != 3 {
		t.Errorf("op вызвана %d раз, ожидалось 3", calls)
	}
}

func TestAttemptsExhausted(t *testing.T) {
	for _, attempts := range []int{1, 4, 0} {
		t.Run(fmt.Sprint("attempts=", attempts), func(t *testing.T) {
			calls := 0
			err := call(t, context.Background(), Policy{Attempts: attempts, BaseDelay: time.Millisecond}, func(context.Context) error {
				calls++
				return fmt.Errorf("попытка %d: %w", calls, errFlaky)
			})
			if !errors.Is(err, errFlaky) {
				t.Errorf("ошибка = %v, ожидалась обёртка над последней ошибкой op", err)
			}
			want := max(attempts, 1)
			if calls != want {
				t.Errorf("op вызвана %d раз, ожидалось %d", calls, want)
			}
		})
	}
}

func TestBackoffDelays(t *testing.T) {
	var stamps []time.Time
	p := Policy{Attempts: 5, BaseDelay: 10 * time.Millisecond, MaxDelay: 30 * time.Millisecond}
	call(t, context.Background(), p, func(context.Context) error {
		stamps = append(stamps, time.Now())
		return errFlaky
	})
	if len(stamps) != 5 {
		t.Fatalf("op вызвана %d раз, ожидалось 5", len(stamps))
	}
	want := []time.Duration{10, 20, 30, 30} // мс: 10, 20, 40→30, 80→30
	for i, w := range want {
		gap := stamps[i+1].Sub(stamps[i])
		if gap < w*time.Millisecond*8/10 {
			t.Errorf("пауза перед попыткой %d = %v, ожидалось не меньше ~%dмс", i+1, gap, w)
		}
		if gap > w*time.Millisecond+150*time.Millisecond {
			t.Errorf("пауза перед попыткой %d = %v, ожидалось около %dмс", i+1, gap, w)
		}
	}
}

func TestPermanent(t *testing.T) {
	errBadRequest := errors.New("400 bad request")
	calls := 0
	err := call(t, context.Background(), Policy{Attempts: 5, BaseDelay: time.Millisecond}, func(context.Context) error {
		calls++
		return Permanent(errBadRequest)
	})
	if calls != 1 {
		t.Errorf("при постоянной ошибке op вызвана %d раз, ожидалось 1", calls)
	}
	if !errors.Is(err, errBadRequest) {
		t.Errorf("ошибка = %v, ожидалось, что errors.Is найдёт исходную ошибку", err)
	}
	if Permanent(errBadRequest).Error() != errBadRequest.Error() {
		t.Errorf("Permanent(err).Error() = %q, ожидалось %q", Permanent(errBadRequest).Error(), errBadRequest.Error())
	}
}

func TestCancelDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	start := time.Now()
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	err := call(t, ctx, Policy{Attempts: 10, BaseDelay: time.Hour}, func(context.Context) error {
		calls++
		return errFlaky
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ошибка = %v, ожидалась обёртка над context.Canceled", err)
	}
	if !errors.Is(err, errFlaky) {
		t.Errorf("ошибка = %v, ожидалось, что она также оборачивает последнюю ошибку op", err)
	}
	if calls != 1 {
		t.Errorf("op вызвана %d раз, ожидалось 1", calls)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("Retry вернулась через %v после отмены — пауза должна прерываться", el)
	}
}

func TestDeadlineBeforeStart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), -time.Second)
	defer cancel()
	calls := 0
	err := call(t, ctx, Policy{Attempts: 3, BaseDelay: time.Millisecond}, func(context.Context) error {
		calls++
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("ошибка = %v, ожидалось context.DeadlineExceeded", err)
	}
	if calls != 0 {
		t.Errorf("с истёкшим ctx op вызвана %d раз, ожидалось 0", calls)
	}
}

func TestPassesContextToOp(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "v")
	var got any
	call(t, ctx, Policy{Attempts: 1}, func(ctx context.Context) error {
		got = ctx.Value(key{})
		return nil
	})
	if got != "v" {
		t.Error("op должна получать контекст, переданный в Retry")
	}
}
