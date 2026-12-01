// Упражнение 15.5 — Retry с экспоненциальной задержкой (решение)
package retry

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Policy — параметры повторов.
type Policy struct {
	Attempts  int
	BaseDelay time.Duration
	MaxDelay  time.Duration
}

// permanentError — маркер «не повторять». Error делегирует исходной ошибке,
// Unwrap позволяет errors.Is/As видеть её сквозь обёртку.
type permanentError struct{ err error }

func (p *permanentError) Error() string { return p.err.Error() }
func (p *permanentError) Unwrap() error { return p.err }

// Permanent помечает ошибку как неповторяемую.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanentError{err: err}
}

// Retry выполняет op с повторами согласно p.
func Retry(ctx context.Context, p Policy, op func(context.Context) error) error {
	attempts := max(p.Attempts, 1)
	var lastErr error

	for k := range attempts {
		if k > 0 {
			if err := sleep(ctx, p.delay(k)); err != nil {
				// Два %w: снаружи можно проверить и причину остановки,
				// и то, на чём споткнулась операция.
				return fmt.Errorf("retry прерван после %d попыток: %w (последняя ошибка: %w)", k, err, lastErr)
			}
		} else if err := ctx.Err(); err != nil {
			return err // контекст мёртв ещё до первой попытки
		}

		lastErr = op(ctx)
		if lastErr == nil {
			return nil
		}
		var pe *permanentError
		if errors.As(lastErr, &pe) {
			return lastErr // повторять бессмысленно
		}
	}
	return fmt.Errorf("исчерпано %d попыток: %w", attempts, lastErr)
}

// delay — пауза перед попыткой k (k >= 1): BaseDelay * 2^(k-1), не больше MaxDelay.
func (p Policy) delay(k int) time.Duration {
	d := p.BaseDelay
	for i := 1; i < k; i++ {
		d *= 2
		if p.MaxDelay > 0 && d >= p.MaxDelay {
			break // дальше удваивать незачем (и можно переполнить int64)
		}
	}
	if p.MaxDelay > 0 && d > p.MaxDelay {
		d = p.MaxDelay
	}
	return d
}

// sleep — прерываемая пауза (как в упражнении 15.1).
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
