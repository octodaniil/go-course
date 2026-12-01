package errgroup

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func waitWithin(t *testing.T, g *Group, d time.Duration) error {
	t.Helper()
	ch := make(chan error, 1)
	go func() { ch <- g.Wait() }()
	select {
	case err := <-ch:
		return err
	case <-time.After(d):
		t.Fatalf("Wait не вернулась за %v", d)
		return nil
	}
}

func TestWaitAllSuccess(t *testing.T) {
	var g Group
	var done atomic.Int32
	for range 10 {
		g.Go(func() error {
			time.Sleep(10 * time.Millisecond)
			done.Add(1)
			return nil
		})
	}
	if err := waitWithin(t, &g, 2*time.Second); err != nil {
		t.Errorf("Wait() = %v, ожидалось nil", err)
	}
	if n := done.Load(); n != 10 {
		t.Errorf("после Wait завершено %d задач из 10", n)
	}
}

func TestWaitEmpty(t *testing.T) {
	var g Group
	if err := waitWithin(t, &g, time.Second); err != nil {
		t.Errorf("Wait() пустой группы = %v, ожидалось nil", err)
	}
}

func TestFirstError(t *testing.T) {
	var g Group
	errFirst := errors.New("первая")
	errSecond := errors.New("вторая")
	var finished atomic.Int32
	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)
		finished.Add(1)
		return errSecond
	})
	g.Go(func() error {
		time.Sleep(10 * time.Millisecond)
		finished.Add(1)
		return errFirst
	})
	g.Go(func() error {
		time.Sleep(50 * time.Millisecond)
		finished.Add(1)
		return nil
	})
	err := waitWithin(t, &g, 2*time.Second)
	if err != errFirst {
		t.Errorf("Wait() = %v, ожидалась первая по времени ошибка %q", err, errFirst)
	}
	if n := finished.Load(); n != 3 {
		t.Errorf("Wait вернулась, когда завершено %d задач из 3 — нужно ждать все", n)
	}
}

func TestFailedChannel(t *testing.T) {
	var g Group
	if g.Failed() == nil {
		t.Fatal("Failed() вернул nil-канал")
	}
	if g.Failed() != g.Failed() {
		t.Error("Failed() должен каждый раз возвращать один и тот же канал")
	}
	var noticed atomic.Bool
	g.Go(func() error {
		// Долгая задача, которая прекращает работу, если соседняя упала.
		select {
		case <-g.Failed():
			noticed.Store(true)
			return nil
		case <-time.After(2 * time.Second):
			return nil
		}
	})
	g.Go(func() error {
		time.Sleep(20 * time.Millisecond)
		return errors.New("сбой")
	})
	start := time.Now()
	if err := waitWithin(t, &g, 3*time.Second); err == nil {
		t.Error("Wait() = nil, ожидалась ошибка")
	}
	if !noticed.Load() {
		t.Error("задача не увидела закрытие Failed() после ошибки соседней задачи")
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("Wait заняла %v — канал Failed() должен закрываться сразу при ошибке", el)
	}
}

func TestFailedNotClosedOnSuccess(t *testing.T) {
	var g Group
	g.Go(func() error { return nil })
	if err := waitWithin(t, &g, time.Second); err != nil {
		t.Fatalf("Wait() = %v", err)
	}
	ch := g.Failed()
	if ch == nil {
		t.Fatal("Failed() вернул nil-канал")
	}
	select {
	case <-ch:
		t.Error("Failed() закрыт, хотя ошибок не было")
	default:
	}
}

func TestManyErrorsNoPanic(t *testing.T) {
	var g Group
	for range 50 {
		g.Go(func() error { return errors.New("x") })
	}
	if err := waitWithin(t, &g, 2*time.Second); err == nil {
		t.Error("Wait() = nil, ожидалась ошибка")
	}
	select {
	case <-g.Failed():
	default:
		t.Error("после ошибок Failed() должен быть закрыт")
	}
}

func TestSetLimit(t *testing.T) {
	var g Group
	g.SetLimit(3)
	var cur, peak, done atomic.Int32
	goReturned := make(chan struct{})
	go func() {
		defer close(goReturned)
		for range 30 {
			g.Go(func() error {
				n := cur.Add(1)
				for {
					p := peak.Load()
					if n <= p || peak.CompareAndSwap(p, n) {
						break
					}
				}
				time.Sleep(5 * time.Millisecond)
				cur.Add(-1)
				done.Add(1)
				return nil
			})
		}
	}()
	select {
	case <-goReturned:
	case <-time.After(5 * time.Second):
		t.Fatal("цикл вызовов Go не завершился за 5с")
	}
	if err := waitWithin(t, &g, 5*time.Second); err != nil {
		t.Errorf("Wait() = %v", err)
	}
	if n := done.Load(); n != 30 {
		t.Errorf("выполнено %d задач из 30", n)
	}
	if p := peak.Load(); p > 3 {
		t.Errorf("одновременно работало %d задач при лимите 3", p)
	}
	if p := peak.Load(); p < 2 {
		t.Errorf("при лимите 3 задачи шли по одной (пик %d)", p)
	}
}
