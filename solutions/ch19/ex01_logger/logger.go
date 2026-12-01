// Упражнение 19.1 — Структурный логгер на log/slog (решение)
package logger

import (
	"context"
	"io"
	"log/slog"
	"time"
)

// New создаёт JSON-логгер с минимальным уровнем level и атрибутом service.
//
// Атрибут service добавляем через With: он «впекается» в хендлер один раз,
// и при каждой записи не нужно его передавать заново.
func New(w io.Writer, level slog.Level, service string) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	return slog.New(h).With(slog.String("service", service))
}

// LogRequest записывает информацию об HTTP-запросе.
func LogRequest(l *slog.Logger, method, path string, status int, dur time.Duration) {
	level := slog.LevelInfo
	switch {
	case status >= 500:
		level = slog.LevelError
	case status >= 400:
		level = slog.LevelWarn
	}
	// LogAttrs работает с типизированными атрибутами и не требует
	// упаковки значений в any — это самый эффективный способ в slog.
	l.LogAttrs(context.Background(), level, "http request",
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Int64("duration_ms", dur.Milliseconds()),
	)
}

// ctxKey — неэкспортируемый тип ключа: никакой другой пакет не сможет
// случайно (или намеренно) перезаписать наше значение в контексте.
type ctxKey struct{}

// WithLogger возвращает контекст, содержащий логгер l.
func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext достаёт логгер из контекста или возвращает slog.Default().
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// WithRequestID возвращает логгер с атрибутом request_id.
// With не меняет исходный логгер, а создаёт новый.
func WithRequestID(l *slog.Logger, id string) *slog.Logger {
	return l.With(slog.String("request_id", id))
}
