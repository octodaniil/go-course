// Упражнение 18.4 — Middleware: логирование, recover, авторизация, цепочки
//
// Middleware — функция, которая принимает http.Handler и возвращает новый
// http.Handler, «оборачивающий» исходный. Реализуй четыре штуки.
//
// 1. Chain(h, m1, m2, m3) — применяет middleware так, чтобы ПЕРВЫЙ в списке
// был самым ВНЕШНИМ: запрос проходит m1 → m2 → m3 → h. То есть результат
// эквивалентен m1(m2(m3(h))). Без middleware — возвращает h.
//
// 2. Logging(out) — после обработки запроса пишет в out ОДНУ строку:
//
//	<МЕТОД> <ПУТЬ> <СТАТУС> <БАЙТ_ТЕЛА>\n      например: "GET /items 404 10\n"
//
// ПУТЬ — r.URL.Path (без query). Если хендлер не вызвал WriteHeader явно,
// статус — 200. БАЙТ_ТЕЛА — сколько байт хендлер записал в тело.
// Запись в out должна быть безопасной при конкурентных запросах (одна строка —
// один вызов out.Write, строки не перемешиваются).
//
// 3. Recover() — если хендлер запаниковал, перехватывает панику и отвечает
// 500 с телом "internal server error\n" (как http.Error). Сервер не падает.
//
// 4. Auth(tokens) — проверяет заголовок "Authorization: Bearer <токен>".
// tokens отображает токен → имя пользователя. Нет заголовка, не та схема или
// неизвестный токен → 401, заголовок "WWW-Authenticate: Bearer", хендлер НЕ
// вызывается. Успех → имя пользователя кладётся в context запроса;
// хендлер достаёт его через UserFrom(r.Context()).
//
// Подсказка: чтобы узнать статус и размер ответа, оберни ResponseWriter
// своим типом, который перехватывает WriteHeader и Write.
// Подсказка: recover() работает только в defer той же горутины.
// Подсказка: ключ контекста — неэкспортируемый тип (type ctxKey struct{}),
// чтобы никто снаружи не мог случайно его перезаписать.
// Подсказка: сравнивай токены через crypto/subtle.ConstantTimeCompare.
package middleware

import (
	"context"
	"io"
	"net/http"
)

// Middleware оборачивает http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain применяет middleware; первый в списке — самый внешний.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	// TODO: реализуй
	return h
}

// Logging пишет строку лога на каждый запрос.
func Logging(out io.Writer) Middleware {
	// TODO: реализуй
	return func(next http.Handler) http.Handler { return next }
}

// Recover превращает панику хендлера в ответ 500.
func Recover() Middleware {
	// TODO: реализуй
	return func(next http.Handler) http.Handler { return next }
}

// Auth пускает только запросы с известным Bearer-токеном.
func Auth(tokens map[string]string) Middleware {
	// TODO: реализуй
	return func(next http.Handler) http.Handler { return next }
}

// UserFrom возвращает имя пользователя, положенное Auth в контекст.
func UserFrom(ctx context.Context) (string, bool) {
	// TODO: реализуй
	return "", false
}
