// Упражнение 19.1 — Структурный логгер на log/slog
//
// Реализуй небольшой пакет-обёртку над log/slog, какой обычно лежит в
// internal/logger реального сервиса.
//
//  1. New(w, level, service) — создаёт *slog.Logger с JSON-хендлером, который
//     пишет в w, отбрасывает записи ниже level и добавляет к КАЖДОЙ записи
//     атрибут service=<service>.
//
//  2. LogRequest(l, method, path, status, dur) — пишет одну запись с сообщением
//     "http request" и атрибутами:
//     method (string), path (string), status (int), duration_ms (int64, миллисекунды).
//     Уровень зависит от статуса: >= 500 — Error, >= 400 — Warn, иначе — Info.
//
//  3. WithLogger(ctx, l) / FromContext(ctx) — положить логгер в контекст и
//     достать его. Если в контексте логгера нет, FromContext возвращает
//     slog.Default().
//
//  4. WithRequestID(l, id) — возвращает НОВЫЙ логгер, добавляющий атрибут
//     request_id ко всем записям. Исходный логгер не меняется.
//
// Пример вывода LogRequest:
//
//	{"time":"...","level":"WARN","msg":"http request","service":"api","method":"GET","path":"/x","status":404,"duration_ms":12}
//
// Подсказка: slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}).
// Подсказка: logger.With(...) возвращает копию с дополнительными атрибутами.
// Подсказка: l.Log(context.Background(), level, msg, attrs...) — запись с уровнем,
// вычисленным в рантайме. Для ключа контекста заведи свой неэкспортируемый тип.
package logger

import (
	"context"
	"io"
	"log/slog"
	"time"
)

// New создаёт JSON-логгер с минимальным уровнем level и атрибутом service.
func New(w io.Writer, level slog.Level, service string) *slog.Logger {
	// TODO: реализуй
	return nil
}

// LogRequest записывает информацию об HTTP-запросе.
func LogRequest(l *slog.Logger, method, path string, status int, dur time.Duration) {
	// TODO: реализуй
}

// WithLogger возвращает контекст, содержащий логгер l.
func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	// TODO: реализуй
	return ctx
}

// FromContext достаёт логгер из контекста или возвращает slog.Default().
func FromContext(ctx context.Context) *slog.Logger {
	// TODO: реализуй
	return nil
}

// WithRequestID возвращает логгер с атрибутом request_id.
func WithRequestID(l *slog.Logger, id string) *slog.Logger {
	// TODO: реализуй
	return nil
}
