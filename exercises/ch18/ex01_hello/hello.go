// Упражнение 18.1 — Первый HTTP-хендлер
//
// Напиши хендлер Hello — обычную функцию с сигнатурой http.HandlerFunc.
//
// Поведение:
//   - Метод GET или HEAD. Любой другой метод → 405 Method Not Allowed
//     и заголовок "Allow: GET, HEAD".
//   - Имя берётся из query-параметра name (?name=Аня), пробелы по краям
//     обрезаются. Нет параметра или он пустой → имя "мир".
//   - Имя длиннее 50 СИМВОЛОВ (рун, не байтов) → 400 Bad Request.
//   - Успех: статус 200, заголовок "Content-Type: text/plain; charset=utf-8",
//     тело "Привет, <имя>!" (без перевода строки в конце).
//
// Примеры:
//
//	GET /hello              → 200 "Привет, мир!"
//	GET /hello?name=%D0%90%D0%BD%D1%8F → 200 "Привет, Аня!"
//	POST /hello             → 405, Allow: GET, HEAD
//
// Подсказка: r.URL.Query().Get("name") — уже раскодированное значение.
// Подсказка: http.Error(w, msg, code) — быстрый способ ответить ошибкой.
// Подсказка: заголовки нужно установить ДО первого вызова w.Write / WriteHeader.
package hello

import "net/http"

// Hello отвечает приветствием.
func Hello(w http.ResponseWriter, r *http.Request) {
	// TODO: реализуй
}
