// Упражнение 15.4 — Таймаут для любой операции (решение)
package timeout

import (
	"context"
	"fmt"
	"time"
)

// WithTimeout выполняет op с ограничением по времени d.
func WithTimeout[T any](ctx context.Context, d time.Duration, op func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel() // освобождаем таймер и сигналим op «хватит», если она ещё работает

	type result struct {
		v   T
		err error
	}
	// Буфер 1: если мы уйдём по таймауту, горутина op всё равно сможет
	// положить результат и завершиться — его просто соберёт GC.
	res := make(chan result, 1)
	go func() {
		v, err := op(ctx)
		res <- result{v, err}
	}()

	select {
	case r := <-res:
		return r.v, r.err
	case <-ctx.Done():
		var zero T
		return zero, fmt.Errorf("операция прервана: %w", ctx.Err())
	}
}
