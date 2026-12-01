// Упражнение 18.6 — Rate-limit middleware (token bucket)
//
// Защити сервис от слишком частых запросов алгоритмом «ведро с токенами»
// (token bucket), отдельным ведром на каждого клиента.
//
// Алгоритм для одного ключа:
//   - у ведра ёмкость burst токенов; новое ведро — полное;
//   - токены пополняются непрерывно со скоростью rate токенов в секунду,
//     но не выше burst;
//   - каждый запрос забирает 1 токен; если токенов < 1 — запрос отклоняется.
//
// 1. New(rate, burst, now) создаёт Limiter. now — источник времени
// (в продакшене time.Now, в тестах — поддельные часы). Если now == nil —
// используй time.Now.
//
// 2. Allow(key) → (ok, retryAfter):
//   - ok == true, если токен был и его забрали; retryAfter == 0;
//   - ok == false, если токена нет; retryAfter — через сколько появится
//     целый токен: (1 - tokens) / rate секунд.
//
// Allow вызывается конкурентно из разных горутин.
//
// 3. Middleware(l, keyFn) — http-middleware: ключ запроса = keyFn(r).
// Если Allow отказал → 429 Too Many Requests, заголовок Retry-After с
// количеством ЦЕЛЫХ секунд, округлённым ВВЕРХ (не меньше 1), и следующий
// хендлер не вызывается. Иначе — запрос передаётся дальше.
//
// 4. ClientIP(r) — ключ по умолчанию: IP-адрес из r.RemoteAddr без порта
// ("192.0.2.1:1234" → "192.0.2.1", "[::1]:80" → "::1"). Если RemoteAddr не
// разбирается — вернуть его как есть.
//
// Пример: rate=1, burst=2. Три запроса в момент t=0: ok, ok, отказ
// (retryAfter=1s). В t=0.5s: отказ (retryAfter=0.5s). В t=1s: ok.
//
// Подсказка: храни для каждого ключа {tokens float64; last time.Time} в map
// под sync.Mutex; при каждом Allow сначала «долей» токены за прошедшее время.
// Подсказка: net.SplitHostPort; math.Ceil.
// Подсказка (на подумать, не проверяется тестами): map растёт бесконечно —
// как бы ты удалял старые вёдра?
package ratelimit

import (
	"net/http"
	"time"
)

// Limiter — набор token bucket'ов по ключам.
type Limiter struct {
	// TODO: поля
}

// New создаёт ограничитель: rate токенов в секунду, ёмкость burst.
func New(rate float64, burst int, now func() time.Time) *Limiter {
	// TODO: реализуй
	return &Limiter{}
}

// Allow пытается забрать токен для key.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	// TODO: реализуй
	return false, 0
}

// Middleware ограничивает частоту запросов.
func Middleware(l *Limiter, keyFn func(*http.Request) string) func(http.Handler) http.Handler {
	// TODO: реализуй
	return func(next http.Handler) http.Handler { return next }
}

// ClientIP возвращает IP клиента из RemoteAddr.
func ClientIP(r *http.Request) string {
	// TODO: реализуй
	return ""
}
