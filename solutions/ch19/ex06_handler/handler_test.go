package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeService — ручная подделка сервиса: хранит заметки в map и умеет
// возвращать заданную ошибку.
type fakeService struct {
	notes map[int]Note
	err   error // если не nil — возвращается из всех методов
}

func (f *fakeService) Create(_ context.Context, title, body string) (Note, error) {
	if f.err != nil {
		return Note{}, f.err
	}
	if title == "" {
		return Note{}, fmt.Errorf("%w: title is required", ErrValidation)
	}
	n := Note{ID: len(f.notes) + 1, Title: title, Body: body}
	f.notes[n.ID] = n
	return n, nil
}

func (f *fakeService) Get(_ context.Context, id int) (Note, error) {
	if f.err != nil {
		return Note{}, f.err
	}
	n, ok := f.notes[id]
	if !ok {
		return Note{}, fmt.Errorf("note %d: %w", id, ErrNotFound)
	}
	return n, nil
}

func newServer(svc NoteService, logOut io.Writer) http.Handler {
	logger := slog.New(slog.NewJSONHandler(logOut, nil))
	return New(svc, logger)
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	if h == nil {
		t.Fatal("New вернула nil")
	}
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errorBody(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("тело ошибки должно быть JSON вида {\"error\": ...}, получено %q", rec.Body.String())
	}
	return resp.Error
}

func TestCreateNote(t *testing.T) {
	svc := &fakeService{notes: map[int]Note{}}
	h := newServer(svc, io.Discard)

	rec := do(t, h, "POST", "/notes", `{"title":"Купить молоко","body":"2 литра"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /notes: статус %d, ожидался 201; тело %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, ожидался application/json", ct)
	}
	if loc := rec.Header().Get("Location"); loc != "/notes/1" {
		t.Errorf("Location = %q, ожидался /notes/1", loc)
	}
	var n Note
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil {
		t.Fatalf("тело ответа не JSON: %v", err)
	}
	want := Note{ID: 1, Title: "Купить молоко", Body: "2 литра"}
	if n != want {
		t.Errorf("ответ = %+v, ожидалось %+v", n, want)
	}
}

func TestCreateNoteErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"битый JSON", `{"title":`, http.StatusBadRequest},
		{"не объект", `[1,2,3]`, http.StatusBadRequest},
		{"лишнее поле", `{"title":"a","author":"me"}`, http.StatusBadRequest},
		{"ошибка валидации сервиса", `{"title":""}`, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newServer(&fakeService{notes: map[int]Note{}}, io.Discard)
			rec := do(t, h, "POST", "/notes", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("статус %d, ожидался %d; тело %q", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if msg := errorBody(t, rec); msg == "" {
				t.Errorf("в ответе пустое поле error")
			}
		})
	}
}

func TestGetNote(t *testing.T) {
	svc := &fakeService{notes: map[int]Note{7: {ID: 7, Title: "t", Body: "b"}}}
	h := newServer(svc, io.Discard)

	rec := do(t, h, "GET", "/notes/7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /notes/7: статус %d, ожидался 200", rec.Code)
	}
	var n Note
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || n != svc.notes[7] {
		t.Errorf("GET /notes/7: тело %q, ожидалась заметка %+v", rec.Body.String(), svc.notes[7])
	}

	tests := []struct {
		target     string
		wantStatus int
	}{
		{"/notes/8", http.StatusNotFound},
		{"/notes/abc", http.StatusBadRequest},
		{"/notes/-1", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			rec := do(t, h, "GET", tt.target, "")
			if rec.Code != tt.wantStatus {
				t.Errorf("GET %s: статус %d, ожидался %d", tt.target, rec.Code, tt.wantStatus)
			}
			if rec.Code == tt.wantStatus && errorBody(t, rec) == "" {
				t.Errorf("в ответе пустое поле error")
			}
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := newServer(&fakeService{notes: map[int]Note{}}, io.Discard)
	rec := do(t, h, "DELETE", "/notes/1", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /notes/1: статус %d, ожидался 405", rec.Code)
	}
}

func TestInternalErrorIsHiddenButLogged(t *testing.T) {
	var logs bytes.Buffer
	secret := errors.New("pq: password authentication failed for user admin")
	h := newServer(&fakeService{notes: map[int]Note{}, err: secret}, &logs)

	rec := do(t, h, "GET", "/notes/1", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус %d, ожидался 500", rec.Code)
	}
	if msg := errorBody(t, rec); msg != "internal error" {
		t.Errorf("клиенту нужно отдавать общее сообщение \"internal error\", а отдано %q", msg)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("детали внутренней ошибки утекли клиенту: %q", rec.Body.String())
	}
	if !strings.Contains(logs.String(), "password authentication failed") || !strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Errorf("внутренняя ошибка должна быть залогирована на уровне ERROR, логи: %q", logs.String())
	}
}
