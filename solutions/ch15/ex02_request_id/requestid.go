// Упражнение 15.2 — Значения запроса с типизированным ключом (решение)
package requestid

import "context"

// User — аутентифицированный пользователь запроса.
type User struct {
	ID   int
	Name string
}

// ctxKey — неэкспортируемый тип ключа. ctx.Value сравнивает ключи через ==,
// а значения интерфейса равны, только если совпадают и ТИП, и значение.
// Поэтому ctxKey(0) никогда не совпадёт ни с int(0), ни со строкой, ни с
// ключом другого пакета — даже с таким же «внутренним» числом.
type ctxKey int

const (
	requestIDKey ctxKey = iota
	userKey
)

// WithRequestID возвращает контекст с идентификатором запроса.
func WithRequestID(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID достаёт идентификатор запроса.
// Форма comma-ok у утверждения типа не паникует, если значения нет (nil).
func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

// WithUser возвращает контекст с пользователем.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFrom достаёт пользователя.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey).(User)
	return u, ok
}
