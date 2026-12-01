package todoapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// call выполняет запрос к хендлеру и возвращает рекордер.
func call(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, want int, what string) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("%s: статус %d, ожидался %d; тело: %s", what, rec.Code, want, rec.Body.String())
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, ожидался application/json", ct)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("ответ не разбирается как JSON: %v; тело: %q", err, rec.Body.String())
	}
	return v
}

func TestEmptyList(t *testing.T) {
	h := NewServer()
	rec := call(t, h, "GET", "/todos", "")
	expectStatus(t, rec, http.StatusOK, "GET /todos")
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("пустой список должен быть [], получено %q", body)
	}
}

func TestCRUD(t *testing.T) {
	h := NewServer()

	// Create
	rec := call(t, h, "POST", "/todos", `{"title":"  купить молоко  "}`)
	expectStatus(t, rec, http.StatusCreated, "POST /todos")
	created := decode[Todo](t, rec)
	if created != (Todo{ID: 1, Title: "купить молоко", Done: false}) {
		t.Errorf("созданная задача = %+v", created)
	}
	if loc := rec.Header().Get("Location"); loc != "/todos/1" {
		t.Errorf("Location = %q, ожидалось /todos/1", loc)
	}
	rec = call(t, h, "POST", "/todos", `{"title":"выучить Go"}`)
	expectStatus(t, rec, http.StatusCreated, "POST /todos (2)")
	if got := decode[Todo](t, rec); got.ID != 2 {
		t.Errorf("второй задаче выдан ID %d, ожидался 2", got.ID)
	}

	// Read
	rec = call(t, h, "GET", "/todos/2", "")
	expectStatus(t, rec, http.StatusOK, "GET /todos/2")
	if got := decode[Todo](t, rec); got != (Todo{ID: 2, Title: "выучить Go"}) {
		t.Errorf("GET /todos/2 = %+v", got)
	}

	// Patch: только done
	rec = call(t, h, "PATCH", "/todos/1", `{"done":true}`)
	expectStatus(t, rec, http.StatusOK, "PATCH /todos/1")
	if got := decode[Todo](t, rec); got != (Todo{ID: 1, Title: "купить молоко", Done: true}) {
		t.Errorf("после PATCH {done:true} = %+v (title не должен измениться)", got)
	}
	// Patch: только title — done должен остаться true
	rec = call(t, h, "PATCH", "/todos/1", `{"title":"купить кефир"}`)
	expectStatus(t, rec, http.StatusOK, "PATCH /todos/1 title")
	if got := decode[Todo](t, rec); got != (Todo{ID: 1, Title: "купить кефир", Done: true}) {
		t.Errorf("после PATCH {title} = %+v (done не должен сброситься)", got)
	}
	// Patch: явный false
	rec = call(t, h, "PATCH", "/todos/1", `{"done":false}`)
	expectStatus(t, rec, http.StatusOK, "PATCH /todos/1 done=false")
	if got := decode[Todo](t, rec); got.Done {
		t.Errorf("PATCH {done:false} не сбросил done: %+v", got)
	}
	call(t, h, "PATCH", "/todos/1", `{"done":true}`)

	// List + фильтры
	rec = call(t, h, "GET", "/todos", "")
	expectStatus(t, rec, http.StatusOK, "GET /todos")
	list := decode[[]Todo](t, rec)
	want := []Todo{{1, "купить кефир", true}, {2, "выучить Go", false}}
	if fmt.Sprint(list) != fmt.Sprint(want) {
		t.Errorf("GET /todos = %+v, ожидалось %+v", list, want)
	}
	rec = call(t, h, "GET", "/todos?done=true", "")
	if got := decode[[]Todo](t, rec); len(got) != 1 || got[0].ID != 1 {
		t.Errorf("GET /todos?done=true = %+v", got)
	}
	rec = call(t, h, "GET", "/todos?done=false", "")
	if got := decode[[]Todo](t, rec); len(got) != 1 || got[0].ID != 2 {
		t.Errorf("GET /todos?done=false = %+v", got)
	}

	// Delete
	rec = call(t, h, "DELETE", "/todos/1", "")
	expectStatus(t, rec, http.StatusNoContent, "DELETE /todos/1")
	if rec.Body.Len() != 0 {
		t.Errorf("204 не должен иметь тела, получено %q", rec.Body.String())
	}
	expectStatus(t, call(t, h, "GET", "/todos/1", ""), http.StatusNotFound, "GET удалённой")
	expectStatus(t, call(t, h, "DELETE", "/todos/1", ""), http.StatusNotFound, "повторный DELETE")

	// ID не переиспользуются
	rec = call(t, h, "POST", "/todos", `{"title":"третья"}`)
	expectStatus(t, rec, http.StatusCreated, "POST после удаления")
	if got := decode[Todo](t, rec); got.ID != 3 {
		t.Errorf("после удаления выдан ID %d, ожидался 3", got.ID)
	}
}

func TestErrors(t *testing.T) {
	h := NewServer()
	call(t, h, "POST", "/todos", `{"title":"есть"}`)

	tests := []struct {
		name, method, target, body string
		code                       int
	}{
		{"нет задачи", "GET", "/todos/99", "", http.StatusNotFound},
		{"id не число", "GET", "/todos/abc", "", http.StatusBadRequest},
		{"id ноль", "GET", "/todos/0", "", http.StatusBadRequest},
		{"id отрицательный", "DELETE", "/todos/-1", "", http.StatusBadRequest},
		{"PATCH нет задачи", "PATCH", "/todos/99", `{"done":true}`, http.StatusNotFound},
		{"битый JSON", "POST", "/todos", `{"title":`, http.StatusBadRequest},
		{"неизвестное поле", "POST", "/todos", `{"title":"x","prio":1}`, http.StatusBadRequest},
		{"пустой title", "POST", "/todos", `{"title":"   "}`, http.StatusUnprocessableEntity},
		{"нет title", "POST", "/todos", `{}`, http.StatusUnprocessableEntity},
		{"PATCH пустой title", "PATCH", "/todos/1", `{"title":""}`, http.StatusUnprocessableEntity},
		{"PATCH битый JSON", "PATCH", "/todos/1", `nope`, http.StatusBadRequest},
		{"плохой фильтр", "GET", "/todos?done=maybe", "", http.StatusBadRequest},
		{"метод на коллекции", "DELETE", "/todos", "", http.StatusMethodNotAllowed},
		{"метод на элементе", "POST", "/todos/1", `{"title":"x"}`, http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := call(t, h, tt.method, tt.target, tt.body)
			expectStatus(t, rec, tt.code, tt.method+" "+tt.target)
			if tt.code != http.StatusMethodNotAllowed {
				var e struct {
					Error string `json:"error"`
				}
				if json.Unmarshal(rec.Body.Bytes(), &e) != nil || e.Error == "" {
					t.Errorf("тело ошибки должно быть {\"error\": ...}, получено %q", rec.Body.String())
				}
			}
		})
	}

	// Ошибки не должны портить данные.
	rec := call(t, h, "GET", "/todos/1", "")
	expectStatus(t, rec, http.StatusOK, "GET /todos/1 после ошибок")
	if got := decode[Todo](t, rec); got.Title != "есть" {
		t.Errorf("задача испорчена ошибочными запросами: %+v", got)
	}
}

func TestIndependentServers(t *testing.T) {
	a, b := NewServer(), NewServer()
	call(t, a, "POST", "/todos", `{"title":"a"}`)
	rec := call(t, b, "GET", "/todos", "")
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("каждый NewServer должен иметь своё хранилище, у второго: %s", got)
	}
}

func TestConcurrent(t *testing.T) {
	h := NewServer()
	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			call(t, h, "POST", "/todos", fmt.Sprintf(`{"title":"задача %d"}`, i))
			call(t, h, "GET", "/todos", "")
		}()
	}
	wg.Wait()

	rec := call(t, h, "GET", "/todos", "")
	expectStatus(t, rec, http.StatusOK, "GET /todos")
	list := decode[[]Todo](t, rec)
	if len(list) != n {
		t.Fatalf("после %d конкурентных POST в списке %d задач", n, len(list))
	}
	for i, td := range list {
		if td.ID != i+1 {
			t.Fatalf("ID должны быть уникальны и идти 1..%d по порядку, на позиции %d ID=%d", n, i, td.ID)
		}
	}
}
