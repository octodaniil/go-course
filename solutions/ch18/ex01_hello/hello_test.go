package hello

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHelloOK(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   string
	}{
		{"без имени", "/hello", "Привет, мир!"},
		{"пустое имя", "/hello?name=", "Привет, мир!"},
		{"пробелы", "/hello?name=" + url.QueryEscape("   "), "Привет, мир!"},
		{"латиница", "/hello?name=Gopher", "Привет, Gopher!"},
		{"кириллица", "/hello?name=" + url.QueryEscape("Аня"), "Привет, Аня!"},
		{"обрезка пробелов", "/hello?name=" + url.QueryEscape("  Пётр "), "Привет, Пётр!"},
		{"ровно 50 рун", "/hello?name=" + url.QueryEscape(strings.Repeat("я", 50)), "Привет, " + strings.Repeat("я", 50) + "!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()
			Hello(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: статус %d, ожидался 200", tt.target, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
				t.Errorf("Content-Type = %q, ожидался %q", ct, "text/plain; charset=utf-8")
			}
			if got := rec.Body.String(); got != tt.want {
				t.Errorf("тело = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestHelloHead(t *testing.T) {
	rec := httptest.NewRecorder()
	Hello(rec, httptest.NewRequest(http.MethodHead, "/hello", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("HEAD: статус %d, ожидался 200", rec.Code)
	}
}

func TestHelloTooLong(t *testing.T) {
	name := strings.Repeat("я", 51) // 51 руна, 102 байта
	rec := httptest.NewRecorder()
	Hello(rec, httptest.NewRequest(http.MethodGet, "/hello?name="+url.QueryEscape(name), nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("имя из 51 руны: статус %d, ожидался 400", rec.Code)
	}

	// 30 рун кириллицы = 60 байт: это НЕ слишком длинно.
	rec = httptest.NewRecorder()
	Hello(rec, httptest.NewRequest(http.MethodGet, "/hello?name="+url.QueryEscape(strings.Repeat("ж", 30)), nil))
	if rec.Code != http.StatusOK {
		t.Errorf("имя из 30 рун (60 байт): статус %d, ожидался 200 — считай руны, а не байты", rec.Code)
	}
}

func TestHelloMethodNotAllowed(t *testing.T) {
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		t.Run(m, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Hello(rec, httptest.NewRequest(m, "/hello", nil))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s: статус %d, ожидался 405", m, rec.Code)
			}
			if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Errorf("%s: Allow = %q, ожидалось %q", m, allow, "GET, HEAD")
			}
		})
	}
}

// Хендлер должен работать и за настоящим сервером (через httptest.NewServer).
func TestHelloServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(Hello))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/hello?name=" + url.QueryEscape("сервер"))
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("чтение тела: %v", err)
	}
	if resp.StatusCode != http.StatusOK || string(body) != "Привет, сервер!" {
		t.Errorf("ответ сервера: %d %q, ожидалось 200 %q", resp.StatusCode, body, "Привет, сервер!")
	}
}
