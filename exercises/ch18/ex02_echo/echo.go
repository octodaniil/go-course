// Упражнение 18.2 — JSON echo: чтение запроса и JSON-ответы
//
// Напиши хендлер Echo, принимающий JSON и отвечающий JSON.
//
// Запрос: POST, Content-Type: application/json, тело
//
//	{"message": "привет", "repeat": 2}
//
// Ответ: 200, Content-Type: application/json, тело
//
//	{"echo":"привет привет","length":13}
//
// где echo — message, повторённое repeat раз через пробел, а length — длина
// echo в СИМВОЛАХ (рунах).
//
// Правила и коды ошибок (проверяй в этом порядке):
//   - метод не POST → 405 и заголовок "Allow: POST";
//   - Content-Type не application/json (параметры вроде "; charset=utf-8"
//     допустимы) → 415 Unsupported Media Type;
//   - тело больше MaxBodyBytes байт → 413 Request Entity Too Large;
//   - некорректный JSON, неизвестные поля, лишние данные после объекта → 400;
//   - message пустой → 422 Unprocessable Entity;
//   - repeat не задан или 0 → считать 1; repeat < 0 или > 5 → 422.
//
// Все ошибки — тоже JSON: {"error": "<описание>"} с Content-Type
// application/json и соответствующим статусом.
//
// Подсказка: http.MaxBytesReader(w, r.Body, MaxBodyBytes) + errors.As с
// *http.MaxBytesError, чтобы отличить 413 от 400.
// Подсказка: mime.ParseMediaType разберёт "application/json; charset=utf-8".
// Подсказка: сделай хелперы writeJSON(w, status, v) и writeError(w, status, msg).
package echo

import "net/http"

// MaxBodyBytes — максимальный размер тела запроса.
const MaxBodyBytes = 1 << 10 // 1 КБ

// Request — тело запроса.
type Request struct {
	Message string `json:"message"`
	Repeat  int    `json:"repeat"`
}

// Response — тело успешного ответа.
type Response struct {
	Echo   string `json:"echo"`
	Length int    `json:"length"`
}

// Echo обрабатывает запрос.
func Echo(w http.ResponseWriter, r *http.Request) {
	// TODO: реализуй
}
