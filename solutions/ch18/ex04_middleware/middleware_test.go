package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// serve вызывает хендлер; паника, не перехваченная Recover, превращается
// в провал теста, а не в падение всего тестового бинарника.
func serve(t *testing.T, h http.Handler, req *http.Request) (rec *httptest.ResponseRecorder) {
	t.Helper()
	rec = httptest.NewRecorder()
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("паника вышла за пределы middleware: %v", p)
		}
	}()
	h.ServeHTTP(rec, req)
	return rec
}

func tag(name string, trace *[]string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*trace = append(*trace, name+">")
			next.ServeHTTP(w, r)
			*trace = append(*trace, "<"+name)
		})
	}
}

func TestChainOrder(t *testing.T) {
	var trace []string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { trace = append(trace, "h") })
	serve(t, Chain(h, tag("a", &trace), tag("b", &trace), tag("c", &trace)), httptest.NewRequest("GET", "/", nil))
	want := "[a> b> c> h <c <b <a]"
	if got := fmt.Sprint(trace); got != want {
		t.Errorf("порядок вызовов %s, ожидалось %s (первый middleware — внешний)", got, want)
	}

	trace = nil
	serve(t, Chain(h), httptest.NewRequest("GET", "/", nil))
	if fmt.Sprint(trace) != "[h]" {
		t.Errorf("Chain без middleware: %v, ожидалось [h]", trace)
	}
}

func TestLogging(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
		target  string
		want    string
	}{
		{"неявный 200", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hello") },
			"GET", "/hi?x=1", "GET /hi 200 5\n"},
		{"явный 201", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, "ok")
			io.WriteString(w, "!!")
		}, "POST", "/items", "POST /items 201 4\n"},
		{"http.Error 404", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "not found", http.StatusNotFound) },
			"GET", "/nope", "GET /nope 404 10\n"},
		{"пустой ответ", func(w http.ResponseWriter, r *http.Request) {}, "DELETE", "/x", "DELETE /x 200 0\n"},
		{"204", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) },
			"DELETE", "/items/1", "DELETE /items/1 204 0\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			rec := serve(t, Logging(&buf)(tt.handler), httptest.NewRequest(tt.method, tt.target, nil))
			if got := buf.String(); got != tt.want {
				t.Errorf("лог = %q, ожидалось %q", got, tt.want)
			}
			// Middleware не должен ломать сам ответ.
			want := httptest.NewRecorder()
			tt.handler(want, httptest.NewRequest(tt.method, tt.target, nil))
			if rec.Code != want.Code || rec.Body.String() != want.Body.String() {
				t.Errorf("ответ искажён: %d %q, ожидалось %d %q", rec.Code, rec.Body.String(), want.Code, want.Body.String())
			}
		})
	}
}

// safeBuffer — потокобезопасный Writer, запоминающий каждый вызов Write.
type safeBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = append(b.lines, string(p))
	return len(p), nil
}

func TestLoggingConcurrent(t *testing.T) {
	out := &safeBuffer{}
	h := Logging(out)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "x") }))
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", fmt.Sprintf("/p%d", i), nil))
		}()
	}
	wg.Wait()
	if len(out.lines) != 20 {
		t.Fatalf("ожидалось 20 вызовов Write (по одному на запрос), получено %d", len(out.lines))
	}
	for _, l := range out.lines {
		if !strings.HasPrefix(l, "GET /p") || !strings.HasSuffix(l, " 200 1\n") {
			t.Errorf("некорректная строка лога %q", l)
		}
	}
}

func TestRecover(t *testing.T) {
	panicky := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("всё сломалось") })
	rec := serve(t, Recover()(panicky), httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("статус после паники %d, ожидался 500", rec.Code)
	}
	if rec.Body.String() != "internal server error\n" {
		t.Errorf("тело после паники %q, ожидалось %q", rec.Body.String(), "internal server error\n")
	}

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "fine") })
	rec = serve(t, Recover()(ok), httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "fine" {
		t.Errorf("Recover исказил нормальный ответ: %d %q", rec.Code, rec.Body.String())
	}
}

func TestAuth(t *testing.T) {
	tokens := map[string]string{"s3cr3t": "alice", "t0k3n": "bob"}
	var called bool
	h := Auth(tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		user, ok := UserFrom(r.Context())
		if !ok {
			http.Error(w, "нет пользователя в контексте", http.StatusTeapot)
			return
		}
		io.WriteString(w, "hello "+user)
	}))

	tests := []struct {
		name   string
		header string
		code   int
		body   string
	}{
		{"alice", "Bearer s3cr3t", 200, "hello alice"},
		{"bob", "Bearer t0k3n", 200, "hello bob"},
		{"нет заголовка", "", 401, ""},
		{"чужой токен", "Bearer wrong", 401, ""},
		{"не та схема", "Basic s3cr3t", 401, ""},
		{"без схемы", "s3cr3t", 401, ""},
		{"пустой токен", "Bearer ", 401, ""},
		{"префикс токена", "Bearer s3cr", 401, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest("GET", "/me", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := serve(t, h, req)
			if rec.Code != tt.code {
				t.Fatalf("Authorization %q: статус %d, ожидался %d; тело %q", tt.header, rec.Code, tt.code, rec.Body.String())
			}
			if tt.code == 401 {
				if called {
					t.Error("при 401 хендлер не должен вызываться")
				}
				if rec.Header().Get("WWW-Authenticate") != "Bearer" {
					t.Errorf("при 401 нужен заголовок WWW-Authenticate: Bearer, получено %q", rec.Header().Get("WWW-Authenticate"))
				}
			} else if rec.Body.String() != tt.body {
				t.Errorf("тело %q, ожидалось %q", rec.Body.String(), tt.body)
			}
		})
	}

	if _, ok := UserFrom(context.Background()); ok {
		t.Error("UserFrom на пустом контексте должен вернуть false")
	}
}

func TestFullChain(t *testing.T) {
	var log bytes.Buffer
	h := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/boom" {
				panic("бум")
			}
			user, _ := UserFrom(r.Context())
			io.WriteString(w, user)
		}),
		Logging(&log), Recover(), Auth(map[string]string{"k": "kate"}),
	)

	req := httptest.NewRequest("GET", "/boom", nil)
	req.Header.Set("Authorization", "Bearer k")
	rec := serve(t, h, req)
	if rec.Code != 500 {
		t.Errorf("паника за Recover: статус %d, ожидался 500", rec.Code)
	}
	req = httptest.NewRequest("GET", "/whoami", nil)
	req.Header.Set("Authorization", "Bearer k")
	serve(t, h, req)
	serve(t, h, httptest.NewRequest("GET", "/whoami", nil))

	want := "GET /boom 500 22\nGET /whoami 200 4\nGET /whoami 401 "
	if !strings.HasPrefix(log.String(), want) {
		t.Errorf("лог цепочки:\n%s\nожидалось начало:\n%s", log.String(), want)
	}
}
