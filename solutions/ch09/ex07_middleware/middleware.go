// Упражнение 9.7 — Цепочка middleware (эталонное решение)
package middleware

import (
	"errors"
	"fmt"
)

// Request — упрощённый запрос.
type Request struct {
	User string
	Path string
}

// Handler обрабатывает запрос. Один метод — как http.Handler.
type Handler interface {
	Serve(req Request) (string, error)
}

// HandlerFunc — адаптер: обычная функция с подходящей сигнатурой становится
// Handler. У типа-функции есть метод, который просто вызывает саму функцию.
type HandlerFunc func(Request) (string, error)

func (f HandlerFunc) Serve(req Request) (string, error) { return f(req) }

var _ Handler = HandlerFunc(nil)

// Middleware оборачивает Handler и возвращает новый Handler.
type Middleware func(Handler) Handler

// Chain оборачивает h так, что mws[0] — самый внешний слой:
// Chain(h, a, b) == a(b(h)). Запрос проходит a -> b -> h, ответ — обратно.
func Chain(h Handler, mws ...Middleware) Handler {
	// Идём с конца: сначала оборачиваем в самый внутренний слой.
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// Logging записывает в log строку до и после обработки.
func Logging(log *[]string) Middleware {
	return func(next Handler) Handler {
		return HandlerFunc(func(req Request) (string, error) {
			*log = append(*log, "-> "+req.Path)
			resp, err := next.Serve(req)
			if err != nil {
				*log = append(*log, "<- "+req.Path+" error: "+err.Error())
			} else {
				*log = append(*log, "<- "+req.Path)
			}
			return resp, err
		})
	}
}

// ErrUnauthorized возвращается, если пользователь не указан.
var ErrUnauthorized = errors.New("unauthorized")

// RequireUser не пускает запросы без пользователя дальше по цепочке.
func RequireUser(next Handler) Handler {
	return HandlerFunc(func(req Request) (string, error) {
		if req.User == "" {
			return "", ErrUnauthorized
		}
		return next.Serve(req)
	})
}

// Recover превращает панику внутреннего обработчика в ошибку.
// Именованные результаты нужны, чтобы deferred-функция могла их изменить.
func Recover(next Handler) Handler {
	return HandlerFunc(func(req Request) (resp string, err error) {
		defer func() {
			if r := recover(); r != nil {
				resp, err = "", fmt.Errorf("panic: %v", r)
			}
		}()
		return next.Serve(req)
	})
}

// Prefix добавляет префикс к успешному ответу.
func Prefix(p string) Middleware {
	return func(next Handler) Handler {
		return HandlerFunc(func(req Request) (string, error) {
			resp, err := next.Serve(req)
			if err != nil {
				return "", err
			}
			return p + resp, nil
		})
	}
}
