package first

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

type source = func(context.Context) (string, error)

func call(t *testing.T, ctx context.Context, srcs ...source) (string, error) {
	t.Helper()
	type r struct {
		v   string
		err error
	}
	ch := make(chan r, 1)
	go func() {
		v, err := First(ctx, srcs...)
		ch <- r{v, err}
	}()
	select {
	case res := <-ch:
		return res.v, res.err
	case <-time.After(3 * time.Second):
		t.Fatal("First не вернулась за 3с")
		return "", nil
	}
}

// after возвращает источник, который через d отвечает v/err (уважая ctx).
func after(d time.Duration, v string, err error) source {
	return func(ctx context.Context) (string, error) {
		select {
		case <-time.After(d):
			return v, err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func TestFastestWins(t *testing.T) {
	v, err := call(t, context.Background(),
		after(200*time.Millisecond, "медленный", nil),
		after(10*time.Millisecond, "быстрый", nil),
		after(100*time.Millisecond, "средний", nil),
	)
	if v != "быстрый" || err != nil {
		t.Errorf("First = (%q, %v), ожидалось (\"быстрый\", nil)", v, err)
	}
}

func TestErrorsDoNotWin(t *testing.T) {
	v, err := call(t, context.Background(),
		after(5*time.Millisecond, "", errors.New("упал быстро")),
		after(40*time.Millisecond, "ok", nil),
	)
	if v != "ok" || err != nil {
		t.Errorf("First = (%q, %v), ожидалось (\"ok\", nil) — ошибка не считается ответом", v, err)
	}
}

func TestAllFail(t *testing.T) {
	e1 := errors.New("e1")
	e2 := errors.New("e2")
	e3 := errors.New("e3")
	v, err := call(t, context.Background(),
		after(30*time.Millisecond, "", e1),
		after(1*time.Millisecond, "", e2),
		after(15*time.Millisecond, "", e3),
	)
	if v != "" || err == nil {
		t.Fatalf("First = (%q, %v), ожидалась ошибка", v, err)
	}
	for _, e := range []error{e1, e2, e3} {
		if !errors.Is(err, e) {
			t.Errorf("ошибка %v не содержит %v — нужен errors.Join всех ошибок", err, e)
		}
	}
	if got := err.Error(); got != "e1\ne2\ne3" {
		t.Errorf("err.Error() = %q, ожидалось \"e1\\ne2\\ne3\" (порядок источников)", got)
	}
}

func TestNoSources(t *testing.T) {
	_, err := call(t, context.Background())
	if !errors.Is(err, ErrNoSources) {
		t.Errorf("First() = %v, ожидалось ErrNoSources", err)
	}
}

func TestLosersCanceledWithCause(t *testing.T) {
	causes := make(chan error, 2)
	loser := func(ctx context.Context) (string, error) {
		select {
		case <-ctx.Done():
			causes <- context.Cause(ctx)
			return "", ctx.Err()
		case <-time.After(2 * time.Second):
			causes <- nil
			return "поздно", nil
		}
	}
	v, err := call(t, context.Background(), loser, after(10*time.Millisecond, "winner", nil), loser)
	if v != "winner" || err != nil {
		t.Fatalf("First = (%q, %v), ожидалось (\"winner\", nil)", v, err)
	}
	for range 2 {
		select {
		case c := <-causes:
			if !errors.Is(c, ErrLost) {
				t.Errorf("проигравший источник увидел причину %v, ожидалось ErrLost", c)
			}
		case <-time.After(time.Second):
			t.Fatal("проигравшие источники не были отменены")
		}
	}
}

func TestParentCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	stubborn := func(context.Context) (string, error) { // игнорирует ctx
		time.Sleep(300 * time.Millisecond)
		return "поздно", nil
	}
	start := time.Now()
	v, err := call(t, ctx, stubborn, after(time.Hour, "никогда", nil))
	if !errors.Is(err, context.Canceled) || v != "" {
		t.Errorf("First = (%q, %v), ожидалось (\"\", context.Canceled)", v, err)
	}
	if el := time.Since(start); el > 200*time.Millisecond {
		t.Errorf("First вернулась через %v после отмены родителя — не жди источники", el)
	}
}

func TestNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 10 {
		call(t, context.Background(),
			after(time.Millisecond, "a", nil),
			after(time.Millisecond, "b", nil),
			func(context.Context) (string, error) { time.Sleep(20 * time.Millisecond); return "c", nil },
		)
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("горутин %d, было %d — источники зависли после возврата First", n, before)
	}
}
