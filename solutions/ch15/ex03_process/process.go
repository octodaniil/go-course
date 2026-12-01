// Упражнение 15.3 — Отменяемая долгая операция (решение)
package process

import (
	"context"
	"fmt"
)

// ProcessAll обрабатывает items по порядку, проверяя ctx перед каждым шагом.
func ProcessAll(ctx context.Context, items []int, step func(int) int) ([]int, error) {
	return process(ctx, items, step, context.Context.Err)
}

// ProcessAllCause как ProcessAll, но возвращает причину отмены.
// context.Cause возвращает причину, переданную в CancelCauseFunc, а для
// контекстов без причины — то же, что ctx.Err().
func ProcessAllCause(ctx context.Context, items []int, step func(int) int) ([]int, error) {
	return process(ctx, items, step, context.Cause)
}

// process — общая реализация; reason решает, какую ошибку отдать наружу.
// context.Context.Err — это выражение-метод: функция func(context.Context) error.
func process(ctx context.Context, items []int, step func(int) int,
	reason func(context.Context) error) ([]int, error) {

	out := make([]int, 0, len(items))
	for i, it := range items {
		// ctx.Err() не блокируется: nil, пока контекст жив, и ошибка после
		// отмены. Проверка между шагами — «точка отмены»: сам step мы
		// прервать не можем, но новых шагов после отмены не начинаем.
		if ctx.Err() != nil {
			return out, fmt.Errorf("остановлено на элементе %d: %w", i, reason(ctx))
		}
		out = append(out, step(it))
	}
	return out, nil
}
