// Упражнение 4.8 — Цепочка middleware
//
// Эталонное решение.
//
// Это тот же приём, что в net/http: обработчик — функция, а middleware —
// функция, которая принимает обработчик и возвращает новый, «обёрнутый».
package middleware

import "fmt"

// Handler обрабатывает запрос и возвращает ответ.
type Handler func(req string) string

// Middleware оборачивает обработчик дополнительным поведением.
type Middleware func(next Handler) Handler

// Chain оборачивает h в middleware так, что mws[0] оказывается самым
// внешним: Chain(h, a, b) == a(b(h)).
func Chain(h Handler, mws ...Middleware) Handler {
	// Оборачиваем с конца: сначала самый внутренний, последним — внешний.
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// Prefix добавляет p в начало ответа.
func Prefix(p string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			return p + next(req)
		}
	}
}

// Logging записывает "-> запрос" до вызова и "<- ответ" после.
func Logging(log *[]string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			*log = append(*log, "-> "+req)
			resp := next(req)
			// Если next запаникует, сюда мы не попадём — и это честно:
			// ответа не было. Чтобы писать «выход» всегда, понадобился бы defer.
			*log = append(*log, "<- "+resp)
			return resp
		}
	}
}

// Recover перехватывает панику внутреннего обработчика и возвращает
// "fallback: значение паники".
func Recover(fallback string) Middleware {
	return func(next Handler) Handler {
		// Именованный результат resp нужен, чтобы отложенная функция
		// могла подменить ответ после паники.
		return func(req string) (resp string) {
			defer func() {
				if r := recover(); r != nil {
					resp = fmt.Sprintf("%s: %v", fallback, r)
				}
			}()
			return next(req)
		}
	}
}

// Cache запоминает ответы на уже встречавшиеся запросы.
func Cache() Middleware {
	return func(next Handler) Handler {
		// Кэш создаётся при оборачивании — у каждой цепочки свой.
		cache := map[string]string{}
		return func(req string) string {
			if resp, ok := cache[req]; ok {
				return resp
			}
			resp := next(req)
			cache[req] = resp
			return resp
		}
	}
}

// Count увеличивает *n при каждом запросе.
func Count(n *int) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			*n++
			return next(req)
		}
	}
}
