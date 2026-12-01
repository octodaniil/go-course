// Упражнение 15.5 — Retry с экспоненциальной задержкой
//
// Реализуй повтор операции с экспоненциальной задержкой (backoff),
// уважающий context:
//
//	err := Retry(ctx, Policy{Attempts: 5, BaseDelay: 100 * time.Millisecond,
//		MaxDelay: time.Second}, func(ctx context.Context) error {
//		return callFlakyService(ctx)
//	})
//
// Правила:
//   - op вызывается не более p.Attempts раз (Attempts <= 0 трактуй как 1);
//   - op вернула nil — Retry сразу возвращает nil;
//   - перед попыткой с номером k (k = 1, 2, ...; попытка 0 — без задержки)
//     ждём BaseDelay * 2^(k-1), но не больше MaxDelay (MaxDelay <= 0 — без
//     ограничения): 100мс, 200мс, 400мс, 800мс, 1с, 1с, ...;
//   - если ошибка «постоянная» (обёрнута через Permanent(err)), повторять
//     бессмысленно — сразу вернуть её (errors.Is на исходную ошибку должен
//     работать);
//   - попытки кончились — вернуть ошибку, оборачивающую последнюю ошибку op;
//   - ctx отменён во время ожидания или до очередной попытки — немедленно
//     вернуть ошибку, оборачивающую И ctx.Err(), И последнюю ошибку op
//     (fmt.Errorf с двумя %w умеет это с Go 1.20), не дожидаясь конца паузы.
//
// Подсказки:
//   - для паузы — select по ctx.Done() и таймеру (вспомни упражнение 15.1);
//   - Permanent — обёртка: type permanentError struct{ err error } с методами
//     Error() и Unwrap(); проверка — errors.As(err, &pe).
package retry

import (
	"context"
	"time"
)

// Policy — параметры повторов.
type Policy struct {
	Attempts  int
	BaseDelay time.Duration
	MaxDelay  time.Duration
}

// Permanent помечает ошибку как неповторяемую.
func Permanent(err error) error {
	// TODO: реализуй
	return err
}

// Retry выполняет op с повторами согласно p.
func Retry(ctx context.Context, p Policy, op func(context.Context) error) error {
	// TODO: реализуй
	return nil
}
