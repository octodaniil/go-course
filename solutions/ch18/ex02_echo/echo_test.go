package echo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(method, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/echo", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	Echo(rec, req)
	return rec
}

func TestEchoOK(t *testing.T) {
	tests := []struct {
		name string
		ct   string
		body string
		want Response
	}{
		{"один раз", "application/json", `{"message":"hi"}`, Response{"hi", 2}},
		{"repeat=0", "application/json", `{"message":"hi","repeat":0}`, Response{"hi", 2}},
		{"кириллица", "application/json", `{"message":"привет","repeat":2}`, Response{"привет привет", 13}},
		{"charset в Content-Type", "application/json; charset=utf-8", `{"message":"go","repeat":5}`, Response{"go go go go go", 14}},
		{"пробелы вокруг", "application/json", "  \n{\"message\": \"x\"}\n", Response{"x", 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(http.MethodPost, tt.ct, tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("статус %d, ожидался 200; тело: %s", rec.Code, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type ответа = %q, ожидался application/json", ct)
			}
			var got Response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("ответ не JSON: %v; тело: %q", err, rec.Body.String())
			}
			if got != tt.want {
				t.Errorf("ответ = %+v, ожидалось %+v", got, tt.want)
			}
		})
	}
}

func TestEchoErrors(t *testing.T) {
	big := `{"message":"` + strings.Repeat("a", MaxBodyBytes) + `"}`
	tests := []struct {
		name   string
		method string
		ct     string
		body   string
		code   int
	}{
		{"GET", http.MethodGet, "application/json", "", http.StatusMethodNotAllowed},
		{"PUT", http.MethodPut, "application/json", `{"message":"x"}`, http.StatusMethodNotAllowed},
		{"нет Content-Type", http.MethodPost, "", `{"message":"x"}`, http.StatusUnsupportedMediaType},
		{"text/plain", http.MethodPost, "text/plain", `{"message":"x"}`, http.StatusUnsupportedMediaType},
		{"слишком большое тело", http.MethodPost, "application/json", big, http.StatusRequestEntityTooLarge},
		{"битый JSON", http.MethodPost, "application/json", `{"message":`, http.StatusBadRequest},
		{"пустое тело", http.MethodPost, "application/json", ``, http.StatusBadRequest},
		{"не объект", http.MethodPost, "application/json", `["x"]`, http.StatusBadRequest},
		{"неизвестное поле", http.MethodPost, "application/json", `{"message":"x","times":2}`, http.StatusBadRequest},
		{"два объекта", http.MethodPost, "application/json", `{"message":"x"}{"message":"y"}`, http.StatusBadRequest},
		{"неверный тип", http.MethodPost, "application/json", `{"message":42}`, http.StatusBadRequest},
		{"пустой message", http.MethodPost, "application/json", `{"message":""}`, http.StatusUnprocessableEntity},
		{"repeat<0", http.MethodPost, "application/json", `{"message":"x","repeat":-1}`, http.StatusUnprocessableEntity},
		{"repeat>5", http.MethodPost, "application/json", `{"message":"x","repeat":6}`, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(tt.method, tt.ct, tt.body)
			if rec.Code != tt.code {
				t.Fatalf("статус %d, ожидался %d; тело: %s", rec.Code, tt.code, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type ошибки = %q, ожидался application/json", ct)
			}
			var e struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Error == "" {
				t.Errorf("тело ошибки должно быть {\"error\": \"...\"}, получено %q", rec.Body.String())
			}
			if tt.code == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != "POST" {
				t.Errorf("для 405 нужен заголовок Allow: POST, получено %q", rec.Header().Get("Allow"))
			}
		})
	}
}
