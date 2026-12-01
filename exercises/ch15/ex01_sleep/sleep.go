// Упражнение 15.1 — Прерываемый сон
//
// time.Sleep нельзя прервать. Реализуй Sleep(ctx, d), который:
//   - если ctx уже отменён — сразу возвращает ctx.Err();
//   - иначе ждёт d и возвращает nil;
//   - если ctx отменили (или истёк его дедлайн) раньше, чем прошло d, —
//     немедленно возвращает ctx.Err() (context.Canceled или
//     context.DeadlineExceeded).
//
// При d <= 0 (и неотменённом ctx) возвращает nil сразу.
//
//	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
//	defer cancel()
//	err := Sleep(ctx, time.Hour) // через ~10 мс: context.DeadlineExceeded
//
// Подсказка: select по ctx.Done() и по каналу таймера. Используй
// time.NewTimer и останавливай его (defer t.Stop()), а не time.After —
// так таймер не живёт до своего срабатывания, если мы вышли раньше.
package sleep

import (
	"context"
	"time"
)

// Sleep ждёт d или отмены ctx — что наступит раньше.
func Sleep(ctx context.Context, d time.Duration) error {
	// TODO: реализуй
	return nil
}
