// Упражнение 15.2 — Значения запроса с типизированным ключом
//
// context.WithValue годится для данных, привязанных к запросу и пересекающих
// границы API: идентификатор запроса, аутентифицированный пользователь,
// trace-id. Чтобы ключи разных пакетов не конфликтовали, ключ должен иметь
// НЕЭКСПОРТИРУЕМЫЙ тип этого пакета — тогда никто снаружи не сможет ни
// подделать, ни случайно перетереть значение.
//
// Реализуй пары «положить / достать»:
//
//	ctx = WithRequestID(ctx, "req-42")
//	id, ok := RequestID(ctx)          // "req-42", true
//
//	ctx = WithUser(ctx, User{ID: 7, Name: "ann"})
//	u, ok := UserFrom(ctx)            // User{7, "ann"}, true
//
// Требования:
//   - если значения нет — нулевое значение и false;
//   - значение, положенное по строковому ключу "request_id" или "user"
//     (context.WithValue(ctx, "request_id", ...)), НЕ должно находиться твоими
//     функциями — это и есть защита от коллизий;
//   - WithRequestID с пустой строкой ничего не кладёт (возвращает ctx как есть);
//   - вложенный WithRequestID «затеняет» внешний (как в обычном context).
//
// Подсказка:
//
//	type ctxKey int
//	const (
//		requestIDKey ctxKey = iota
//		userKey
//	)
//
// Достать значение: v, ok := ctx.Value(requestIDKey).(string).
package requestid

import "context"

// User — аутентифицированный пользователь запроса.
type User struct {
	ID   int
	Name string
}

// WithRequestID возвращает контекст с идентификатором запроса.
func WithRequestID(ctx context.Context, id string) context.Context {
	// TODO: реализуй
	return ctx
}

// RequestID достаёт идентификатор запроса.
func RequestID(ctx context.Context) (string, bool) {
	// TODO: реализуй
	return "", false
}

// WithUser возвращает контекст с пользователем.
func WithUser(ctx context.Context, u User) context.Context {
	// TODO: реализуй
	return ctx
}

// UserFrom достаёт пользователя.
func UserFrom(ctx context.Context) (User, bool) {
	// TODO: реализуй
	return User{}, false
}
