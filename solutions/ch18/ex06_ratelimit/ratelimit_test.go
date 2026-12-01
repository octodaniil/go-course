package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock — управляемые часы для детерминированных тестов.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *fakeClock { return &fakeClock{t: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func TestAllowExample(t *testing.T) {
	clk := newClock()
	l := New(1, 2, clk.Now)

	steps := []struct {
		advance time.Duration
		ok      bool
		retry   time.Duration
	}{
		{0, true, 0},
		{0, true, 0},
		{0, false, time.Second},
		{500 * time.Millisecond, false, 500 * time.Millisecond},
		{500 * time.Millisecond, true, 0},
		{0, false, time.Second},
		{10 * time.Second, true, 0}, // за 10 с накопилось бы 10, но ёмкость 2
		{0, true, 0},
		{0, false, time.Second},
	}
	for i, s := range steps {
		clk.Advance(s.advance)
		ok, retry := l.Allow("alice")
		if ok != s.ok || retry != s.retry {
			t.Fatalf("шаг %d: Allow = (%v, %v), ожидалось (%v, %v)", i+1, ok, retry, s.ok, s.retry)
		}
	}
}

func TestAllowPerKey(t *testing.T) {
	clk := newClock()
	l := New(2, 1, clk.Now)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("первый запрос a должен пройти")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("второй запрос a должен быть отклонён (burst=1)")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("у b своё ведро — первый запрос должен пройти")
	}
	_, retry := l.Allow("a")
	if retry != 500*time.Millisecond {
		t.Errorf("rate=2: retryAfter = %v, ожидалось 500ms", retry)
	}
	clk.Advance(500 * time.Millisecond)
	if ok, _ := l.Allow("a"); !ok {
		t.Error("через 500ms при rate=2 токен должен появиться")
	}
}

func TestDefaultClock(t *testing.T) {
	l := New(1, 1, nil) // nil → time.Now
	if ok, _ := l.Allow("x"); !ok {
		t.Fatal("с часами по умолчанию первый запрос должен пройти")
	}
	if ok, retry := l.Allow("x"); ok || retry <= 0 || retry > time.Second {
		t.Errorf("второй запрос: (%v, %v), ожидался отказ с retryAfter в (0, 1s]", ok, retry)
	}
}

func TestAllowConcurrent(t *testing.T) {
	clk := newClock() // время стоит — пополнения нет
	l := New(1, 10, clk.Now)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := l.Allow("shared"); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := allowed.Load(); n != 10 {
		t.Errorf("из 100 конкурентных запросов прошло %d, ожидалось ровно 10 (burst)", n)
	}
}

func TestClientIP(t *testing.T) {
	tests := map[string]string{
		"192.0.2.1:1234":    "192.0.2.1",
		"[::1]:80":          "::1",
		"[2001:db8::1]:443": "2001:db8::1",
		"unix-socket":       "unix-socket",
	}
	for addr, want := range tests {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr
		if got := ClientIP(r); got != want {
			t.Errorf("ClientIP(RemoteAddr=%q) = %q, ожидалось %q", addr, got, want)
		}
	}
}

func TestMiddleware(t *testing.T) {
	clk := newClock()
	l := New(0.5, 2, clk.Now) // токен раз в 2 секунды
	var calls atomic.Int32
	h := Middleware(l, ClientIP)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write([]byte("ok"))
	}))

	do := func(ip string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = ip + ":5555"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}

	for i := range 2 {
		if rec := do("10.0.0.1"); rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("запрос %d: %d %q, ожидалось 200 \"ok\"", i+1, rec.Code, rec.Body.String())
		}
	}
	rec := do("10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("третий запрос: статус %d, ожидался 429", rec.Code)
	}
	if ra := rec.Header().Get("Retry-After"); ra != "2" {
		t.Errorf("Retry-After = %q, ожидалось \"2\"", ra)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("при 429 хендлер не должен вызываться: вызовов %d, ожидалось 2", n)
	}

	clk.Advance(1500 * time.Millisecond) // до токена осталось 0.5 с → Retry-After округляется вверх до 1
	rec = do("10.0.0.1")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "1" {
		t.Errorf("через 1.5с: %d, Retry-After=%q; ожидалось 429 и \"1\"", rec.Code, rec.Header().Get("Retry-After"))
	}

	if rec := do("10.0.0.2"); rec.Code != http.StatusOK {
		t.Errorf("другой IP ограничиваться не должен: статус %d", rec.Code)
	}

	clk.Advance(500 * time.Millisecond)
	if rec := do("10.0.0.1"); rec.Code != http.StatusOK {
		t.Errorf("через 2с токен должен появиться: статус %d", rec.Code)
	}
}
