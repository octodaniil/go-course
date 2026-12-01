// Упражнение 15.3 — Отменяемая долгая операция
//
// Есть долгая пакетная обработка: каждый элемент обрабатывается функцией
// step (она сама по себе не знает про context и может работать, скажем,
// 10 мс). Реализуй ProcessAll так, чтобы её можно было прервать:
//
//	out, err := ProcessAll(ctx, items, step)
//
// Требования:
//   - элементы обрабатываются по порядку, out[i] = step(items[i]);
//   - ПЕРЕД обработкой каждого элемента проверяется ctx; если он отменён,
//     функция немедленно возвращает уже готовые результаты (out той длины,
//     сколько успели обработать) и ошибку;
//   - ошибка должна оборачивать ctx.Err() (errors.Is(err, context.Canceled)
//     или errors.Is(err, context.DeadlineExceeded)) и содержать номер
//     элемента, на котором остановились, например
//     "остановлено на элементе 3: context canceled";
//   - если всё обработано — out целиком и nil.
//
// Кроме того, реализуй ProcessAllCause — то же самое, но вместо ctx.Err()
// оборачивает context.Cause(ctx): если контекст отменили через
// context.WithCancelCause(...) с причиной, наружу должна уйти эта причина.
//
// Подсказка: неблокирующая проверка отмены — if err := ctx.Err(); err != nil.
// Через select с default тоже можно, но ctx.Err() проще.
package process

import "context"

// ProcessAll обрабатывает items по порядку, проверяя ctx перед каждым шагом.
func ProcessAll(ctx context.Context, items []int, step func(int) int) ([]int, error) {
	// TODO: реализуй
	return nil, nil
}

// ProcessAllCause как ProcessAll, но возвращает причину отмены.
func ProcessAllCause(ctx context.Context, items []int, step func(int) int) ([]int, error) {
	// TODO: реализуй
	return nil, nil
}
