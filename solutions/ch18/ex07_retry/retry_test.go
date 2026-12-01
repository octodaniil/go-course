package retry

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// scripted — тестовый сервер, отвечающий по заранее заданному сценарию.
// Код 0 в сценарии означает «оборвать соединение» (сетевая ошибка у клиента).
// Когда сценарий кончается, повторяется последний элемент.
type scripted struct {
	mu     sync.Mutex
	codes  []int
	calls  int
	bodies []string
}

func (s *scripted) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	i := s.calls
	s.calls++
	s.bodies = append(s.bodies, string(b))
	code := s.codes[min(i, len(s.codes)-1)]
	s.mu.Unlock()
	if code == 0 {
		panic(http.ErrAbortHandler) // сервер рвёт соединение без ответа
	}
	w.WriteHeader(code)
	io.WriteString(w, http.StatusText(code))
}

func (s *scripted) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func newServer(t *testing.T, codes ...int) (*scripted, *httptest.Server) {
	t.Helper()
	s := &scripted{codes: codes}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return s, srv
}

// call вызывает Do и требует успешный ответ.
func call(t *testing.T, ctx context.Context, c *http.Client, req *http.Request, p Policy) *http.Response {
	t.Helper()
	resp, err := Do(ctx, c, req, p)
	if err != nil {
		t.Fatalf("Do: неожиданная ошибка %v", err)
	}
	if resp == nil {
		t.Fatal("Do вернул nil-ответ без ошибки")
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

var fast = Policy{MaxAttempts: 5, BaseDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}

func TestRetryUntilSuccess(t *testing.T) {
	tests := []struct {
		name      string
		codes     []int
		wantCode  int
		wantCalls int
	}{
		{"сразу 200", []int{200}, 200, 1},
		{"503, 503, 200", []int{503, 503, 200}, 200, 3},
		{"502, 504, 429, 201", []int{502, 504, 429, 201}, 201, 4},
		{"обрыв соединения, потом 200", []int{0, 200}, 200, 2},
		{"400 не повторяется", []int{400, 200}, 400, 1},
		{"404 не повторяется", []int{404, 200}, 404, 1},
		{"500 не повторяется", []int{500, 200}, 500, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, srv := newServer(t, tt.codes...)
			req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
			resp := call(t, context.Background(), srv.Client(), req, fast)
			if resp.StatusCode != tt.wantCode {
				t.Errorf("статус %d, ожидался %d", resp.StatusCode, tt.wantCode)
			}
			if got := s.count(); got != tt.wantCalls {
				t.Errorf("сервер получил %d запросов, ожидалось %d", got, tt.wantCalls)
			}
			body, _ := io.ReadAll(resp.Body)
			if string(body) != http.StatusText(tt.wantCode) {
				t.Errorf("тело %q, ожидалось %q (тело последнего ответа должно быть непрочитанным)", body, http.StatusText(tt.wantCode))
			}
		})
	}
}

func TestAttemptsExhausted(t *testing.T) {
	s, srv := newServer(t, 503)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	p := fast
	p.MaxAttempts = 3
	resp := call(t, context.Background(), srv.Client(), req, p)
	if resp.StatusCode != 503 {
		t.Errorf("статус %d, ожидался 503 последней попытки", resp.StatusCode)
	}
	if got := s.count(); got != 3 {
		t.Errorf("сервер получил %d запросов, ожидалось 3 (MaxAttempts)", got)
	}
}

func TestAttemptsExhaustedNetworkError(t *testing.T) {
	s, srv := newServer(t, 0)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	p := fast
	p.MaxAttempts = 2
	resp, err := Do(context.Background(), srv.Client(), req, p)
	if err == nil {
		if resp != nil {
			resp.Body.Close()
		}
		t.Fatal("ожидалась сетевая ошибка последней попытки, получено nil")
	}
	if got := s.count(); got != 2 {
		t.Errorf("сервер получил %d запросов, ожидалось 2", got)
	}
}

func TestMaxAttemptsBelowOne(t *testing.T) {
	s, srv := newServer(t, 503, 200)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	resp := call(t, context.Background(), srv.Client(), req, Policy{MaxAttempts: 0})
	if resp.StatusCode != 503 || s.count() != 1 {
		t.Errorf("MaxAttempts=0: статус %d, запросов %d; ожидалось 503 и ровно 1 попытка", resp.StatusCode, s.count())
	}
}

func TestBodyResent(t *testing.T) {
	s, srv := newServer(t, 503, 502, 200)
	req, _ := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader(`{"item":"книга"}`))
	call(t, context.Background(), srv.Client(), req, fast)
	if len(s.bodies) != 3 {
		t.Fatalf("сервер получил %d запросов, ожидалось 3", len(s.bodies))
	}
	for i, b := range s.bodies {
		if b != `{"item":"книга"}` {
			t.Errorf("попытка %d пришла с телом %q, ожидалось исходное тело", i+1, b)
		}
	}
}

func TestNonRewindableBodyNotRetried(t *testing.T) {
	s, srv := newServer(t, 503, 200)
	// io.MultiReader скрывает тип strings.Reader: NewRequest не сможет
	// заполнить GetBody, и повторить тело будет нечем.
	req, _ := http.NewRequest(http.MethodPost, srv.URL, io.MultiReader(strings.NewReader("data")))
	if req.GetBody != nil {
		t.Fatal("тест сломан: GetBody не должен быть заполнен")
	}
	resp := call(t, context.Background(), srv.Client(), req, fast)
	if resp.StatusCode != 503 || s.count() != 1 {
		t.Errorf("тело без GetBody: статус %d, запросов %d; ожидалось 503 и ровно 1 попытка", resp.StatusCode, s.count())
	}
}

func TestBackoff(t *testing.T) {
	// Задержки: 20, 40, 80 мс → не меньше 140 мс суммарно.
	_, srv := newServer(t, 503, 503, 503, 200)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	start := time.Now()
	resp := call(t, context.Background(), srv.Client(), req,
		Policy{MaxAttempts: 4, BaseDelay: 20 * time.Millisecond})
	elapsed := time.Since(start)
	if resp.StatusCode != 200 {
		t.Fatalf("статус %d, ожидался 200", resp.StatusCode)
	}
	if elapsed < 140*time.Millisecond {
		t.Errorf("прошло %v, ожидалось не меньше 140ms (20+40+80): задержка должна удваиваться", elapsed)
	}
	if elapsed > 3*time.Second {
		t.Errorf("прошло %v — слишком долго", elapsed)
	}
}

func TestMaxDelayCap(t *testing.T) {
	// База 30 мс, потолок 40 мс: задержки 30, 40, 40, 40 → 150..~1000 мс.
	// Без потолка было бы 30+60+120+240 = 450 мс и больше.
	_, srv := newServer(t, 503, 503, 503, 503, 200)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	start := time.Now()
	call(t, context.Background(), srv.Client(), req,
		Policy{MaxAttempts: 5, BaseDelay: 30 * time.Millisecond, MaxDelay: 40 * time.Millisecond})
	elapsed := time.Since(start)
	if elapsed < 150*time.Millisecond {
		t.Errorf("прошло %v, ожидалось не меньше 150ms", elapsed)
	}
	if elapsed >= 440*time.Millisecond {
		t.Errorf("прошло %v: похоже, MaxDelay не ограничивает задержку", elapsed)
	}
}

func TestContextCancelDuringWait(t *testing.T) {
	s, srv := newServer(t, 503)
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	type result struct {
		resp *http.Response
		err  error
	}
	done := make(chan result, 1)
	go func() {
		resp, err := Do(ctx, srv.Client(), req, Policy{MaxAttempts: 10, BaseDelay: 10 * time.Second})
		done <- result{resp, err}
	}()
	select {
	case r := <-done:
		if r.resp != nil {
			r.resp.Body.Close()
		}
		if !errors.Is(r.err, context.DeadlineExceeded) {
			t.Errorf("ошибка %v, ожидалась context.DeadlineExceeded", r.err)
		}
		if got := s.count(); got != 1 {
			t.Errorf("сервер получил %d запросов, ожидался 1", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Do не прервал ожидание при отмене контекста")
	}
}
