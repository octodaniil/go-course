// Упражнение 9.7 — Цепочка middleware
//
// Так устроены HTTP-серверы в Go: обработчик — это интерфейс с одним методом,
// а middleware — функция, которая принимает Handler и возвращает новый Handler,
// добавляя поведение «до» и «после».
//
// Реализуй:
//   - HandlerFunc.Serve — просто вызывает саму функцию (адаптер функции к
//     интерфейсу, как http.HandlerFunc);
//   - Chain(h, mws...) — оборачивает h так, что mws[0] — самый ВНЕШНИЙ слой:
//     Chain(h, a, b) эквивалентно a(b(h)). Без middleware возвращает h;
//   - Logging(&log) — перед вызовом добавляет в log "-> <path>", после —
//     "<- <path>" или, если была ошибка, "<- <path> error: <текст ошибки>";
//   - RequireUser — если req.User пустой, возвращает ("", ErrUnauthorized) и
//     НЕ вызывает следующий обработчик;
//   - Recover — если следующий обработчик запаниковал, возвращает
//     ("", ошибку с текстом "panic: <значение паники>");
//   - Prefix(p) — добавляет p в начало успешного ответа; при ошибке
//     возвращает ("", err).
//
// Подсказка: внутри middleware удобно возвращать HandlerFunc(func(req Request) ...).
// Подсказка: чтобы deferred-функция в Recover могла поменять возвращаемые
// значения, сделай их именованными.
package middleware

import "errors"

// Request — упрощённый запрос.
type Request struct {
	User string
	Path string
}

// Handler обрабатывает запрос.
type Handler interface {
	Serve(req Request) (string, error)
}

// HandlerFunc — адаптер функции к интерфейсу Handler.
type HandlerFunc func(Request) (string, error)

func (f HandlerFunc) Serve(req Request) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Middleware оборачивает Handler.
type Middleware func(Handler) Handler

// Chain собирает цепочку: mws[0] — внешний слой.
func Chain(h Handler, mws ...Middleware) Handler {
	// TODO: реализуй
	return h
}

// Logging пишет в log строки до и после обработки.
func Logging(log *[]string) Middleware {
	return func(next Handler) Handler {
		// TODO: реализуй
		return next
	}
}

// ErrUnauthorized возвращается, если пользователь не указан.
var ErrUnauthorized = errors.New("unauthorized")

// RequireUser не пускает запросы без пользователя.
func RequireUser(next Handler) Handler {
	// TODO: реализуй
	return next
}

// Recover превращает панику в ошибку.
func Recover(next Handler) Handler {
	// TODO: реализуй
	return next
}

// Prefix добавляет префикс к успешному ответу.
func Prefix(p string) Middleware {
	return func(next Handler) Handler {
		// TODO: реализуй
		return next
	}
}
