// Упражнение 18.6 — Rate-limit middleware (token bucket) (решение)
package ratelimit

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// bucket — состояние одного ведра.
type bucket struct {
	tokens float64
	last   time.Time // момент последнего пополнения
}

// Limiter — набор token bucket'ов по ключам.
//
// Один мьютекс на всю map — просто и достаточно для большинства сервисов.
// При очень высокой нагрузке map шардируют (N map'ов со своими мьютексами).
type Limiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	now     func() time.Time
	buckets map[string]*bucket
}

// New создаёт ограничитель: rate токенов в секунду, ёмкость burst.
func New(rate float64, burst int, now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{
		rate:    rate,
		burst:   float64(burst),
		now:     now,
		buckets: make(map[string]*bucket),
	}
}

// Allow пытается забрать токен для key.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now} // новое ведро — полное
		l.buckets[key] = b
	} else {
		// «Ленивое» пополнение: не нужен таймер, тикающий для каждого ключа,
		// достаточно досчитать токены за прошедшее время при обращении.
		elapsed := now.Sub(b.last).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
			b.last = now
		}
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := (1 - b.tokens) / l.rate // секунд до появления целого токена
	return false, time.Duration(wait * float64(time.Second))
}

// Middleware ограничивает частоту запросов.
func Middleware(l *Limiter, keyFn func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, retry := l.Allow(keyFn(r))
			if !ok {
				// Retry-After — целые секунды; округляем вверх, чтобы клиент,
				// послушно подождав, гарантированно получил токен.
				secs := max(1, int(math.Ceil(retry.Seconds())))
				w.Header().Set("Retry-After", strconv.Itoa(secs))
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP возвращает IP клиента из RemoteAddr.
//
// Осторожно: за обратным прокси RemoteAddr — это адрес прокси. Тогда IP берут
// из X-Forwarded-For, но ТОЛЬКО если прокси доверенный: иначе клиент подделает
// заголовок и обойдёт лимит.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
