// Упражнение 15.4 — Таймаут для любой операции
//
// Реализуй обобщённую функцию
//
//	WithTimeout[T any](ctx context.Context, d time.Duration,
//		op func(context.Context) (T, error)) (T, error)
//
// Она создаёт дочерний контекст с таймаутом d, запускает op в отдельной
// горутине и ждёт:
//   - op завершилась вовремя — вернуть её результат и ошибку как есть;
//   - истёк таймаут или отменён родительский ctx — вернуть нулевое
//     значение T и ошибку, оборачивающую ctx.Err() дочернего контекста
//     (context.DeadlineExceeded или context.Canceled), НЕ дожидаясь op.
//     Это важно: op может игнорировать контекст и работать сколь угодно долго,
//     а WithTimeout всё равно должна вернуться вовремя.
//
// Горутина с op не должна навсегда зависнуть после того, как WithTimeout
// вернулась (утечка!): когда op всё-таки закончит, ей должно быть куда
// положить результат.
//
// Подсказки:
//   - ctx, cancel := context.WithTimeout(ctx, d); defer cancel() — cancel
//     вызывай всегда, иначе таймер контекста живёт до срабатывания;
//   - результат передавай через канал с буфером 1;
//   - select { case r := <-res: ... case <-ctx.Done(): ... }.
package timeout

import (
	"context"
	"time"
)

// WithTimeout выполняет op с ограничением по времени d.
func WithTimeout[T any](ctx context.Context, d time.Duration, op func(context.Context) (T, error)) (T, error) {
	// TODO: реализуй
	var zero T
	return zero, nil
}
