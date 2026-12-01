package graceful

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// listen открывает листенер на свободном порту localhost и закрывает его
// в конце теста (повторный Close безопасен — ошибка игнорируется).
func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}

// startRun запускает Run в горутине и возвращает канал с её результатом.
// Если Run вернулся до отмены контекста — тест сразу падает.
func startRun(t *testing.T, ctx context.Context, srv *http.Server, ln net.Listener, timeout time.Duration) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, srv, ln, timeout) }()
	select {
	case err := <-done:
		t.Fatalf("Run вернулся до отмены контекста (err = %v): сервер должен работать, пока ctx жив", err)
	case <-time.After(100 * time.Millisecond):
	}
	return done
}

// waitRun ждёт результата Run не дольше d.
func waitRun(t *testing.T, done <-chan error, d time.Duration) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		t.Fatalf("Run не завершился за %v после отмены контекста", d)
		return nil
	}
}

var client = &http.Client{Timeout: 3 * time.Second}

func get(url string) (int, string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), err
}

// Этап 1: сервер с таймаутами.

func TestNewServer(t *testing.T) {
	h := http.NotFoundHandler()
	srv := NewServer(":9999", h)
	if srv == nil {
		t.Fatal("NewServer вернула nil")
	}
	if srv.Addr != ":9999" {
		t.Errorf("Addr = %q, ожидалось %q", srv.Addr, ":9999")
	}
	if srv.Handler == nil {
		t.Error("Handler не установлен")
	}
	timeouts := []struct {
		name string
		d    time.Duration
	}{
		{"ReadHeaderTimeout", srv.ReadHeaderTimeout},
		{"ReadTimeout", srv.ReadTimeout},
		{"WriteTimeout", srv.WriteTimeout},
		{"IdleTimeout", srv.IdleTimeout},
	}
	for _, tt := range timeouts {
		t.Run(tt.name, func(t *testing.T) {
			if tt.d <= 0 {
				t.Errorf("%s = %v: нулевой таймаут означает «ждать вечно»", tt.name, tt.d)
			}
			if tt.d > 5*time.Minute {
				t.Errorf("%s = %v: слишком большой таймаут", tt.name, tt.d)
			}
		})
	}
	if srv.ReadHeaderTimeout > srv.ReadTimeout {
		t.Errorf("ReadHeaderTimeout (%v) больше ReadTimeout (%v): заголовки — часть запроса",
			srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
}

// Этап 2: обслуживание и штатная остановка.

func TestRunServesAndStops(t *testing.T) {
	ln := listen(t)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	})}
	t.Cleanup(func() { srv.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(t, ctx, srv, ln, time.Second)

	url := "http://" + ln.Addr().String() + "/"
	code, body, err := get(url)
	if err != nil || code != http.StatusOK || body != "ok" {
		t.Fatalf("GET до остановки = %d %q, %v; ожидалось 200 \"ok\"", code, body, err)
	}

	cancel()
	if err := waitRun(t, done, 2*time.Second); err != nil {
		t.Errorf("Run при штатной остановке = %v, ожидался nil (ErrServerClosed — не ошибка)", err)
	}
	if _, _, err := get(url); err == nil {
		t.Error("после остановки сервер всё ещё принимает запросы")
	}
}

func TestRunWaitsForInFlightRequests(t *testing.T) {
	ln := listen(t)
	started := make(chan struct{})
	release := make(chan struct{})
	var finished atomic.Bool
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		finished.Store(true)
		io.WriteString(w, "done")
	})}
	t.Cleanup(func() { srv.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(t, ctx, srv, ln, 5*time.Second)

	type result struct {
		code int
		body string
		err  error
	}
	resCh := make(chan result, 1)
	go func() {
		code, body, err := get("http://" + ln.Addr().String() + "/slow")
		resCh <- result{code, body, err}
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("обработчик так и не получил запрос")
	}
	cancel() // остановка, пока запрос «в полёте»

	// Run не должен вернуться, пока обработчик работает.
	select {
	case err := <-done:
		t.Fatalf("Run вернулся (%v), не дождавшись активного запроса", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)

	select {
	case r := <-resCh:
		if r.err != nil || r.code != http.StatusOK || r.body != "done" {
			t.Errorf("активный запрос при остановке = %d %q, %v; ожидалось 200 \"done\"", r.code, r.body, r.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("клиент не получил ответ")
	}
	if err := waitRun(t, done, 2*time.Second); err != nil {
		t.Errorf("Run = %v, ожидался nil", err)
	}
	if !finished.Load() {
		t.Error("Run вернулся раньше, чем завершился обработчик")
	}
}

// Этап 3: ошибки.

func TestRunShutdownTimeout(t *testing.T) {
	ln := listen(t)
	started := make(chan struct{})
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-block: // «зависший» обработчик: не реагирует даже на отмену
		case <-time.After(10 * time.Second):
		}
	})}
	t.Cleanup(func() { srv.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(t, ctx, srv, ln, 100*time.Millisecond)

	clientErr := make(chan error, 1)
	go func() {
		_, _, err := get("http://" + ln.Addr().String() + "/hang")
		clientErr <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("обработчик так и не получил запрос")
	}

	begin := time.Now()
	cancel()
	err := waitRun(t, done, 2*time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Run при истёкшем shutdownTimeout = %v, ожидалась ошибка с context.DeadlineExceeded", err)
	}
	if el := time.Since(begin); el > time.Second {
		t.Errorf("Run ждал %v при shutdownTimeout = 100ms", el)
	}
	// После неудачного Shutdown соединения должны быть закрыты принудительно:
	// клиент получает ошибку, а не ждёт свой таймаут.
	select {
	case err := <-clientErr:
		if err == nil {
			t.Error("клиент «зависшего» запроса получил ответ — ожидался разрыв соединения")
		}
	case <-time.After(2 * time.Second):
		t.Error("соединение «зависшего» запроса не закрыто после таймаута Shutdown (забыл srv.Close?)")
	}
}

func TestRunServeError(t *testing.T) {
	ln := listen(t)
	ln.Close() // Serve на закрытом листенере сразу вернёт ошибку
	srv := &http.Server{Handler: http.NotFoundHandler()}
	t.Cleanup(func() { srv.Close() })

	done := make(chan error, 1)
	go func() { done <- Run(context.Background(), srv, ln, time.Second) }()
	select {
	case err := <-done:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			t.Errorf("Run с закрытым листенером = %v, ожидалась ошибка Serve", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run не вернул ошибку Serve: при падении Serve ждать отмены контекста бессмысленно")
	}
}
