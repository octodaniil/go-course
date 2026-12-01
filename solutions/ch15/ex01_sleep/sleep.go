// Упражнение 15.1 — Прерываемый сон (решение)
package sleep

import (
	"context"
	"time"
)

// Sleep ждёт d или отмены ctx — что наступит раньше.
func Sleep(ctx context.Context, d time.Duration) error {
	// Сначала проверяем отмену: если ctx уже отменён, select ниже при d <= 0
	// мог бы выбрать любую из готовых веток (выбор случаен), а нам нужен
	// детерминированный ответ.
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
	}

	t := time.NewTimer(d)
	defer t.Stop() // освобождаем таймер, если выходим по отмене

	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
