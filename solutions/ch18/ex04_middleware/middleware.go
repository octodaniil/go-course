// Упражнение 18.4 — Middleware: логирование, recover, авторизация, цепочки (решение)
package middleware

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

// Middleware оборачивает http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain применяет middleware; первый в списке — самый внешний.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	// Оборачиваем с конца: последний middleware ближе всего к хендлеру,
	// первый — снаружи. Chain(h, a, b) == a(b(h)).
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// statusRecorder запоминает статус и число байт тела.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wroteHeader { // повторные WriteHeader net/http игнорирует — мы тоже
		s.status, s.wroteHeader = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(p []byte) (int, error) {
	if !s.wroteHeader {
		// Write без WriteHeader означает неявный 200.
		s.status, s.wroteHeader = http.StatusOK, true
	}
	n, err := s.ResponseWriter.Write(p)
	s.bytes += n
	return n, err
}

// Unwrap позволяет http.ResponseController добраться до исходного writer
// (Flush, SetWriteDeadline и т.п. продолжат работать через обёртку).
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Logging пишет строку лога на каждый запрос.
func Logging(out io.Writer) Middleware {
	var mu sync.Mutex // out может быть небезопасен для конкурентной записи
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			// Формируем строку целиком и пишем одним вызовом — строки разных
			// запросов не перемешаются.
			line := fmt.Sprintf("%s %s %d %d\n", r.Method, r.URL.Path, rec.status, rec.bytes)
			mu.Lock()
			io.WriteString(out, line)
			mu.Unlock()
		})
	}
}

// Recover превращает панику хендлера в ответ 500.
func Recover() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				p := recover()
				if p == nil {
					return
				}
				// http.ErrAbortHandler — «штатная» паника для обрыва ответа;
				// её нужно пробросить дальше, серверу.
				if p == http.ErrAbortHandler {
					panic(p)
				}
				log.Printf("panic: %s %s: %v", r.Method, r.URL.Path, p)
				// Если хендлер уже начал писать ответ, поменять статус нельзя,
				// но для типичного случая этого достаточно.
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// ctxKey — неэкспортируемый тип ключа: коллизия с чужими ключами невозможна.
type ctxKey struct{}

// Auth пускает только запросы с известным Bearer-токеном.
func Auth(tokens map[string]string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := authenticate(tokens, r.Header.Get("Authorization"))
			if !ok {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return // next не вызываем
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func authenticate(tokens map[string]string, header string) (string, bool) {
	token, found := strings.CutPrefix(header, "Bearer ")
	if !found || token == "" {
		return "", false
	}
	// Сравнение за постоянное время: по времени ответа нельзя подобрать токен
	// посимвольно. Перебираем все токены, не выходя досрочно.
	user, ok := "", false
	for t, u := range tokens {
		if subtle.ConstantTimeCompare([]byte(t), []byte(token)) == 1 {
			user, ok = u, true
		}
	}
	return user, ok
}

// UserFrom возвращает имя пользователя, положенное Auth в контекст.
func UserFrom(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(ctxKey{}).(string)
	return user, ok
}
