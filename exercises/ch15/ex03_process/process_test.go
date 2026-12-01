package process

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func double(x int) int { return x * 2 }

func TestProcessAllComplete(t *testing.T) {
	out, err := ProcessAll(context.Background(), []int{1, 2, 3}, double)
	if err != nil {
		t.Fatalf("ProcessAll = ошибка %v, ожидалось nil", err)
	}
	if !slices.Equal(out, []int{2, 4, 6}) {
		t.Errorf("ProcessAll = %v, ожидалось [2 4 6]", out)
	}
}

func TestProcessAllEmpty(t *testing.T) {
	out, err := ProcessAll(context.Background(), nil, double)
	if err != nil || len(out) != 0 {
		t.Errorf("ProcessAll(nil) = (%v, %v), ожидалось пусто и nil", out, err)
	}
}

func TestProcessAllCancelMidway(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	items := []int{10, 20, 30, 40, 50}
	calls := 0
	step := func(x int) int {
		calls++
		if calls == 3 {
			cancel() // отмена во время обработки третьего элемента
		}
		return x + 1
	}
	out, err := ProcessAll(ctx, items, step)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ошибка = %v, ожидалась обёртка над context.Canceled", err)
	}
	if !slices.Equal(out, []int{11, 21, 31}) {
		t.Errorf("частичный результат = %v, ожидалось [11 21 31]", out)
	}
	if calls != 3 {
		t.Errorf("step вызвана %d раз, ожидалось 3 — после отмены новые элементы не обрабатываются", calls)
	}
	if !strings.Contains(err.Error(), "3") {
		t.Errorf("текст ошибки %q должен содержать номер элемента 3", err.Error())
	}
}

func TestProcessAllAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	out, err := ProcessAll(ctx, []int{1, 2}, func(x int) int { calls++; return x })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ошибка = %v, ожидалось context.Canceled", err)
	}
	if len(out) != 0 || calls != 0 {
		t.Errorf("с отменённым ctx обработано %d элементов (out=%v), ожидалось 0", calls, out)
	}
}

func TestProcessAllTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	items := make([]int, 100)
	slow := func(x int) int { time.Sleep(10 * time.Millisecond); return x }
	start := time.Now()
	out, err := ProcessAll(ctx, items, slow)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("ошибка = %v, ожидалось context.DeadlineExceeded", err)
	}
	if len(out) == 0 || len(out) >= 100 {
		t.Errorf("обработано %d из 100 — ожидалась частичная обработка", len(out))
	}
	if el := time.Since(start); el > 500*time.Millisecond {
		t.Errorf("ProcessAll с таймаутом 50мс работала %v", el)
	}
}

func TestProcessAllCause(t *testing.T) {
	errQuota := errors.New("квота исчерпана")
	ctx, cancel := context.WithCancelCause(context.Background())
	calls := 0
	step := func(x int) int {
		calls++
		if calls == 2 {
			cancel(errQuota)
		}
		return x
	}
	out, err := ProcessAllCause(ctx, []int{1, 2, 3, 4}, step)
	if !errors.Is(err, errQuota) {
		t.Errorf("ProcessAllCause: ошибка = %v, ожидалась причина %q", err, errQuota)
	}
	if !slices.Equal(out, []int{1, 2}) {
		t.Errorf("частичный результат = %v, ожидалось [1 2]", out)
	}
	// А обычная ProcessAll на том же контексте видит лишь context.Canceled.
	_, err = ProcessAll(ctx, []int{1}, step)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ProcessAll на отменённом с причиной ctx: ошибка = %v, ожидалось context.Canceled", err)
	}
}

func TestProcessAllCauseComplete(t *testing.T) {
	out, err := ProcessAllCause(context.Background(), []int{5}, double)
	if err != nil || !slices.Equal(out, []int{10}) {
		t.Errorf("ProcessAllCause = (%v, %v), ожидалось ([10], nil)", out, err)
	}
}
