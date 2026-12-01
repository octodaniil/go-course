// Упражнение 4.8 — Цепочка middleware
//
// Итоговое упражнение главы: функциональные типы, замыкания, вариативные
// параметры, defer и recover вместе. Это тот же приём, что используется
// в net/http (глава про HTTP).
//
// Handler — обработчик: получает запрос (строку), возвращает ответ.
// Middleware — функция, которая принимает Handler и возвращает НОВЫЙ Handler,
// добавляющий какое-то поведение вокруг исходного.
//
// 1. Chain(h Handler, mws ...Middleware) Handler — обернуть h так, чтобы
// ПЕРВЫЙ middleware был самым внешним: Chain(h, a, b) == a(b(h)).
// Chain(h) без middleware == h.
//
// 2. Prefix(p string) Middleware — дописать p в начало ответа.
// Chain(echo, Prefix("[a]"), Prefix("[b]"))("x") == "[a][b]echo:x".
//
// 3. Logging(log *[]string) Middleware — перед вызовом следующего
// обработчика дописать в *log "-> <запрос>", после — "<- <ответ>".
//
// 4. Recover(fallback string) Middleware — если внутренний обработчик
// паникует, вернуть ответ "<fallback>: <значение паники>".
//
// 5. Cache() Middleware — запоминать ответы: для уже встречавшегося запроса
// не вызывать следующий обработчик, а вернуть сохранённый ответ.
// Каждая цепочка, созданная с новым Cache(), имеет свой кэш.
//
// 6. Count(n *int) Middleware — увеличивать *n на каждый запрос.
//
// Проверка: go test ./exercises/ch04/ex08_middleware
//
// Подсказка: каркас любого middleware:
//
//	func Something() Middleware {
//		return func(next Handler) Handler {
//			return func(req string) string {
//				// до
//				resp := next(req)
//				// после
//				return resp
//			}
//		}
//	}
//
// Подсказка: в Recover внутренней функции нужен именованный результат.
// Подсказка: кэш — map[string]string; подумай, на каком уровне вложенности
// его создавать, чтобы у каждой цепочки был свой.
package middleware

// Handler обрабатывает запрос и возвращает ответ.
type Handler func(req string) string

// Middleware оборачивает обработчик дополнительным поведением.
type Middleware func(next Handler) Handler

// Chain оборачивает h в middleware; mws[0] — самый внешний.
func Chain(h Handler, mws ...Middleware) Handler {
	// TODO: реализуй
	return func(string) string { return "" }
}

// Prefix добавляет p в начало ответа.
func Prefix(p string) Middleware {
	// TODO: реализуй
	return func(next Handler) Handler { return next }
}

// Logging записывает "-> запрос" до вызова и "<- ответ" после.
func Logging(log *[]string) Middleware {
	// TODO: реализуй
	return func(next Handler) Handler { return next }
}

// Recover перехватывает панику внутреннего обработчика.
func Recover(fallback string) Middleware {
	// TODO: реализуй
	return func(next Handler) Handler { return next }
}

// Cache запоминает ответы на уже встречавшиеся запросы.
func Cache() Middleware {
	// TODO: реализуй
	return func(next Handler) Handler { return next }
}

// Count увеличивает *n при каждом запросе.
func Count(n *int) Middleware {
	// TODO: реализуй
	return func(next Handler) Handler { return next }
}
