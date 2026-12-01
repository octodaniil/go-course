// Упражнение 19.6 — HTTP-слой поверх сервиса
//
// Собираем верхний слой сервиса заметок. Хендлер ничего не знает о хранилище:
// он зависит только от интерфейса NoteService и логгера, которые передаются
// в конструктор New.
//
// Маршруты (используй http.ServeMux с шаблонами Go 1.22):
//
//	POST /notes        тело {"title": "...", "body": "..."}
//	                   → 201, JSON заметки, заголовок Location: /notes/{id}
//	GET  /notes/{id}   → 200, JSON заметки
//
// Правила ответов (Content-Type всегда application/json):
//   - Битый JSON, не объект, неизвестные поля в теле → 400 {"error": "<описание>"}.
//   - id не целое положительное число → 400.
//   - errors.Is(err, ErrValidation) → 422 {"error": err.Error()}.
//   - errors.Is(err, ErrNotFound)   → 404 {"error": "note not found"}.
//   - Любая другая ошибка → 500 {"error": "internal error"}. Подробности
//     клиенту НЕ отдавать (там могут быть пароли, SQL и т.п.), а записать
//     в лог на уровне Error вместе с текстом исходной ошибки.
//   - Неверный метод → 405 (ServeMux 1.22 делает это сам).
//
// Подсказка: json.NewDecoder(r.Body) + dec.DisallowUnknownFields().
// Подсказка: заведи хелперы writeJSON(w, status, v) и writeError(w, status, msg)
// и одну функцию, переводящую ошибку сервиса в HTTP-статус.
// Подсказка: r.PathValue("id") + strconv.Atoi.
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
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

// New собирает http.Handler со всеми маршрутами.
func New(svc NoteService, logger *slog.Logger) http.Handler {
	// TODO: реализуй
	return http.NotFoundHandler()
}
