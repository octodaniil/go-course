package shortener

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// seqGen возвращает генератор, выдающий коды по порядку из списка.
func seqGen(codes ...string) func() string {
	var mu sync.Mutex
	i := 0
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		c := codes[i%len(codes)]
		i++
		return c
	}
}

// Этап 1: хранилище.

var _ Store = (*MemoryStore)(nil)

func TestMemoryStore(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore()
	if s == nil {
		t.Fatal("NewMemoryStore вернула nil")
	}
	if err := s.Save(ctx, Link{Code: "abc", URL: "https://go.dev"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := s.Save(ctx, Link{Code: "abc", URL: "https://other"}); !errors.Is(err, ErrCodeTaken) {
		t.Errorf("Save с занятым кодом = %v, ожидалась ErrCodeTaken", err)
	}
	l, err := s.Get(ctx, "abc")
	if err != nil || l.URL != "https://go.dev" {
		t.Errorf("Get(abc) = %+v, %v", l, err)
	}
	for range 3 {
		if err := s.IncrementHits(ctx, "abc"); err != nil {
			t.Fatalf("IncrementHits: %v", err)
		}
	}
	if l, _ := s.Get(ctx, "abc"); l.Hits != 3 {
		t.Errorf("Hits = %d, ожидалось 3", l.Hits)
	}
	if err := s.IncrementHits(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("IncrementHits(нет кода) = %v, ожидалась ErrNotFound", err)
	}
	if err := s.Delete(ctx, "abc"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(ctx, "abc"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get после Delete = %v, ожидалась ErrNotFound", err)
	}
	if err := s.Delete(ctx, "abc"); !errors.Is(err, ErrNotFound) {
		t.Errorf("повторный Delete = %v, ожидалась ErrNotFound", err)
	}
}

// Этап 2: сервис.

func TestServiceShorten(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore(), seqGen("gen001", "gen002"))
	if svc == nil {
		t.Fatal("NewService вернула nil")
	}

	l, err := svc.Shorten(ctx, "https://go.dev/doc", "")
	if err != nil || l.Code != "gen001" || l.URL != "https://go.dev/doc" {
		t.Fatalf("Shorten = %+v, %v; ожидался код gen001", l, err)
	}
	l, err = svc.Shorten(ctx, "  http://example.com  ", "my-link_1")
	if err != nil || l.Code != "my-link_1" || l.URL != "http://example.com" {
		t.Fatalf("Shorten с custom-кодом = %+v, %v", l, err)
	}

	tests := []struct {
		name, url, code string
		wantErr         error
	}{
		{"пустой URL", "", "", ErrInvalidURL},
		{"нет схемы", "go.dev", "", ErrInvalidURL},
		{"ftp", "ftp://files.example.com", "", ErrInvalidURL},
		{"нет хоста", "https://", "", ErrInvalidURL},
		{"javascript", "javascript:alert(1)", "", ErrInvalidURL},
		{"слишком длинный", "https://x.io/" + strings.Repeat("a", 2048), "", ErrInvalidURL},
		{"короткий код", "https://go.dev", "ab", ErrInvalidCode},
		{"плохие символы", "https://go.dev", "привет", ErrInvalidCode},
		{"слэш в коде", "https://go.dev", "a/b/c", ErrInvalidCode},
		{"занятый код", "https://go.dev", "my-link_1", ErrCodeTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svc.Shorten(ctx, tt.url, tt.code); !errors.Is(err, tt.wantErr) {
				t.Errorf("Shorten(%q, %q) = %v, ожидалась %v", tt.url, tt.code, err, tt.wantErr)
			}
		})
	}
}

func TestServiceRetriesOnCollision(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore(), seqGen("aaa", "aaa", "aaa", "bbb"))
	if _, err := svc.Shorten(ctx, "https://a.io", ""); err != nil {
		t.Fatalf("первый Shorten: %v", err)
	}
	l, err := svc.Shorten(ctx, "https://b.io", "")
	if err != nil || l.Code != "bbb" {
		t.Errorf("при коллизии сервис должен перегенерировать код: получили %+v, %v; ожидался код bbb", l, err)
	}

	stuck := NewService(NewMemoryStore(), seqGen("same"))
	_, _ = stuck.Shorten(ctx, "https://a.io", "")
	if _, err := stuck.Shorten(ctx, "https://b.io", ""); err == nil {
		t.Error("если генератор всё время выдаёт занятый код, Shorten должна вернуть ошибку, а не зациклиться")
	}
}

func TestDefaultGenerator(t *testing.T) {
	svc := NewService(NewMemoryStore(), nil)
	if svc == nil {
		t.Fatal("NewService вернула nil")
	}
	seen := map[string]bool{}
	for i := range 50 {
		l, err := svc.Shorten(context.Background(), fmt.Sprintf("https://x.io/%d", i), "")
		if err != nil {
			t.Fatalf("Shorten с генератором по умолчанию: %v", err)
		}
		if len(l.Code) != 7 || !validCodeForTest(l.Code) {
			t.Errorf("код по умолчанию %q: ожидалось 7 символов [A-Za-z0-9]", l.Code)
		}
		if seen[l.Code] {
			t.Errorf("повтор кода %q", l.Code)
		}
		seen[l.Code] = true
	}
}

func validCodeForTest(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func TestServiceResolveCountsHits(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore(), seqGen("code1"))
	_, _ = svc.Shorten(ctx, "https://go.dev", "")
	for range 2 {
		u, err := svc.Resolve(ctx, "code1")
		if err != nil || u != "https://go.dev" {
			t.Fatalf("Resolve = %q, %v", u, err)
		}
	}
	l, err := svc.Stats(ctx, "code1")
	if err != nil || l.Hits != 2 {
		t.Errorf("Stats = %+v, %v; ожидалось Hits=2", l, err)
	}
	if _, err := svc.Resolve(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Resolve(нет кода) = %v, ожидалась ErrNotFound", err)
	}
}

// Этап 3: HTTP API.

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	h := NewHandler(NewService(NewMemoryStore(), seqGen("xyz123", "xyz124", "xyz125")))
	if h == nil {
		t.Fatal("NewHandler вернула nil")
	}
	return h
}

func request(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Host = "sho.rt"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPICreateAndRedirect(t *testing.T) {
	h := newAPI(t)
	rec := request(h, "POST", "/api/links", `{"url":"https://go.dev/blog"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/links: статус %d, ожидался 201; тело %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, ожидался application/json", ct)
	}
	var resp LinkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("тело не JSON: %v", err)
	}
	want := LinkResponse{Code: "xyz123", URL: "https://go.dev/blog", ShortURL: "http://sho.rt/xyz123", Hits: 0}
	if resp != want {
		t.Errorf("ответ = %+v, ожидалось %+v", resp, want)
	}

	rec = request(h, "GET", "/xyz123", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /xyz123: статус %d, ожидался 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://go.dev/blog" {
		t.Errorf("Location = %q, ожидался https://go.dev/blog", loc)
	}

	rec = request(h, "GET", "/api/links/xyz123", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/links/xyz123: статус %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Hits != 1 {
		t.Errorf("после одного перехода hits = %d, ожидалось 1", resp.Hits)
	}
}

func TestAPIErrors(t *testing.T) {
	h := newAPI(t)
	if rec := request(h, "POST", "/api/links", `{"url":"https://a.io","code":"taken"}`); rec.Code != http.StatusCreated {
		t.Fatalf("подготовка: статус %d", rec.Code)
	}
	tests := []struct {
		name, method, target, body string
		want                       int
	}{
		{"битый JSON", "POST", "/api/links", `{"url":`, http.StatusBadRequest},
		{"плохой URL", "POST", "/api/links", `{"url":"not a url"}`, http.StatusBadRequest},
		{"плохой код", "POST", "/api/links", `{"url":"https://a.io","code":"!"}`, http.StatusBadRequest},
		{"занятый код", "POST", "/api/links", `{"url":"https://b.io","code":"taken"}`, http.StatusConflict},
		{"нет кода — редирект", "GET", "/nothing", "", http.StatusNotFound},
		{"нет кода — статистика", "GET", "/api/links/nothing", "", http.StatusNotFound},
		{"нет кода — удаление", "DELETE", "/api/links/nothing", "", http.StatusNotFound},
		{"не тот метод", "PUT", "/api/links", "", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(h, tt.method, tt.target, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("%s %s: статус %d, ожидался %d; тело %s", tt.method, tt.target, rec.Code, tt.want, rec.Body)
			}
			if tt.want != http.StatusMethodNotAllowed {
				var e struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Error == "" {
					t.Errorf("тело ошибки должно быть JSON {\"error\": \"...\"}, получено %q", rec.Body.String())
				}
			}
		})
	}
}

func TestAPIDelete(t *testing.T) {
	h := newAPI(t)
	request(h, "POST", "/api/links", `{"url":"https://a.io"}`)
	rec := request(h, "DELETE", "/api/links/xyz123", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE: статус %d, ожидался 204", rec.Code)
	}
	if rec := request(h, "GET", "/xyz123", ""); rec.Code != http.StatusNotFound {
		t.Errorf("после удаления GET /xyz123: статус %d, ожидался 404", rec.Code)
	}
}

func TestAPIEndToEnd(t *testing.T) {
	srv := httptest.NewServer(newAPI(t))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/links", "application/json", strings.NewReader(`{"url":"https://pkg.go.dev"}`))
	if err != nil {
		t.Fatal(err)
	}
	var lr LinkResponse
	err = json.NewDecoder(resp.Body).Decode(&lr)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("создание через настоящий HTTP: статус %d, %v", resp.StatusCode, err)
	}
	if !strings.HasPrefix(lr.ShortURL, srv.URL) {
		t.Errorf("short_url = %q, ожидался префикс %q", lr.ShortURL, srv.URL)
	}

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // не следовать редиректу
	}}
	resp, err = client.Get(lr.ShortURL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://pkg.go.dev" {
		t.Errorf("переход по короткой ссылке: статус %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestAPIConcurrentCreates(t *testing.T) {
	h := NewHandler(NewService(NewMemoryStore(), nil))
	if h == nil {
		t.Fatal("NewHandler вернула nil")
	}
	var wg sync.WaitGroup
	codes := make(chan string, 40)
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := request(h, "POST", "/api/links", fmt.Sprintf(`{"url":"https://x.io/%d"}`, i))
			var lr LinkResponse
			_ = json.Unmarshal(rec.Body.Bytes(), &lr)
			codes <- lr.Code
		}()
	}
	wg.Wait()
	close(codes)
	seen := map[string]bool{}
	for c := range codes {
		if c == "" || seen[c] {
			t.Errorf("пустой или повторяющийся код %q при конкурентном создании", c)
		}
		seen[c] = true
	}
}
