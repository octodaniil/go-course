// Упражнение 19.6 — HTTP-слой поверх сервиса (решение)
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// Note — заметка.
type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Ошибки сервисного слоя, которые хендлер умеет переводить в HTTP-статусы.
var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation failed")
)

// NoteService — то, что хендлеру нужно от бизнес-логики.
type NoteService interface {
	Create(ctx context.Context, title, body string) (Note, error)
	Get(ctx context.Context, id int) (Note, error)
}

// api хранит зависимости хендлеров. Методы-хендлеры получают их через
// получатель — никаких глобальных переменных.
type api struct {
	svc    NoteService
	logger *slog.Logger
}

// New собирает http.Handler со всеми маршрутами.
func New(svc NoteService, logger *slog.Logger) http.Handler {
	a := &api{svc: svc, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", a.createNote)
	mux.HandleFunc("GET /notes/{id}", a.getNote)
	return mux
}

type createRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (a *api) createNote(w http.ResponseWriter, r *http.Request) {
	// Ограничиваем размер тела: без этого клиент может прислать гигабайт.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	n, err := a.svc.Create(r.Context(), req.Title, req.Body)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/notes/%d", n.ID))
	writeJSON(w, http.StatusCreated, n)
}

func (a *api) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}
	n, err := a.svc.Get(r.Context(), id)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// handleError — единственное место, где доменные ошибки превращаются
// в HTTP-статусы. Сервис про HTTP ничего не знает.
func (a *api) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "note not found")
	default:
		// Детали — в лог, клиенту — общее сообщение.
		a.logger.ErrorContext(r.Context(), "request failed",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Any("err", err),
		)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // заголовки уже ушли — ошибку записи вернуть некуда
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
