// Упражнение 18.3 — CRUD API для списка дел (решение)
package todoapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Todo — задача.
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// store — потокобезопасное хранилище. Хендлеры net/http выполняются каждый
// в своей горутине, поэтому любое общее состояние нужно защищать.
type store struct {
	mu     sync.Mutex
	nextID int
	todos  map[int]Todo // храним значения: наружу отдаются копии, гонок нет
}

// server связывает хранилище и маршруты.
type server struct {
	st  *store
	mux *http.ServeMux
}

// NewServer создаёт обработчик API с пустым хранилищем.
func NewServer() http.Handler {
	s := &server{
		st:  &store{nextID: 1, todos: map[int]Todo{}},
		mux: http.NewServeMux(),
	}
	// Шаблоны Go 1.22: метод + путь + {wildcard}. Для других методов на этих
	// путях ServeMux сам ответит 405 с заголовком Allow.
	s.mux.HandleFunc("GET /todos", s.list)
	s.mux.HandleFunc("POST /todos", s.create)
	s.mux.HandleFunc("GET /todos/{id}", s.get)
	s.mux.HandleFunc("PATCH /todos/{id}", s.patch)
	s.mux.HandleFunc("DELETE /todos/{id}", s.delete)
	return s.mux
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	var filter *bool
	if v := r.URL.Query().Get("done"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "done должен быть true или false")
			return
		}
		filter = &b
	}

	s.st.mu.Lock()
	out := make([]Todo, 0, len(s.st.todos)) // make, а не var: пустой список → [], не null
	for _, t := range s.st.todos {
		if filter == nil || t.Done == *filter {
			out = append(out, t)
		}
	}
	s.st.mu.Unlock() // сериализуем ответ уже без блокировки

	slices.SortFunc(out, func(a, b Todo) int { return a.ID - b.ID })
	writeJSON(w, http.StatusOK, out)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		writeError(w, http.StatusUnprocessableEntity, "title не должен быть пустым")
		return
	}

	s.st.mu.Lock()
	t := Todo{ID: s.st.nextID, Title: title}
	s.st.nextID++ // ID монотонно растёт и не переиспользуется после удаления
	s.st.todos[t.ID] = t
	s.st.mu.Unlock()

	w.Header().Set("Location", "/todos/"+strconv.Itoa(t.ID))
	writeJSON(w, http.StatusCreated, t)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	s.st.mu.Lock()
	t, found := s.st.todos[id]
	s.st.mu.Unlock()
	if !found {
		writeError(w, http.StatusNotFound, "задача не найдена")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *server) patch(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	// Указатели отличают «поле не передано» (nil) от «передано пустое/false».
	var in struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Title != nil {
		trimmed := strings.TrimSpace(*in.Title)
		if trimmed == "" {
			writeError(w, http.StatusUnprocessableEntity, "title не должен быть пустым")
			return
		}
		in.Title = &trimmed
	}

	// Чтение-изменение-запись под одной блокировкой, иначе два PATCH
	// могут перезаписать изменения друг друга.
	s.st.mu.Lock()
	t, found := s.st.todos[id]
	if found {
		if in.Title != nil {
			t.Title = *in.Title
		}
		if in.Done != nil {
			t.Done = *in.Done
		}
		s.st.todos[id] = t
	}
	s.st.mu.Unlock()

	if !found {
		writeError(w, http.StatusNotFound, "задача не найдена")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *server) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	s.st.mu.Lock()
	_, found := s.st.todos[id]
	delete(s.st.todos, id)
	s.st.mu.Unlock()

	if !found {
		writeError(w, http.StatusNotFound, "задача не найдена")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseID достаёт {id} из пути; при ошибке сам отвечает 400.
func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id должен быть положительным целым числом")
		return 0, false
	}
	return id, true
}

const maxBody = 1 << 20

// decodeJSON читает из тела ровно один JSON-объект без неизвестных полей.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("некорректный JSON: " + err.Error())
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("некорректный JSON: лишние данные после объекта")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("todoapi: кодирование ответа: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
