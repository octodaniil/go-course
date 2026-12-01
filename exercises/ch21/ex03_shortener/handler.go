package shortener

import "net/http"

// Этап 3. HTTP API (http.ServeMux с шаблонами Go 1.22):
//
//	POST   /api/links         {"url": "...", "code": "необязательно"}
//	                          → 201 LinkResponse
//	GET    /api/links/{code}  → 200 LinkResponse
//	DELETE /api/links/{code}  → 204 без тела
//	GET    /{code}            → 302, Location: исходный URL (и +1 к hits)
//
// short_url строится как "http://" + r.Host + "/" + code.
//
// Ошибки — JSON {"error": "..."} и статусы:
//
//	битый JSON                      → 400
//	ErrInvalidURL, ErrInvalidCode   → 400
//	ErrCodeTaken                    → 409
//	ErrNotFound                     → 404
//	прочее                          → 500 (детали не раскрывать)
//
// Подсказка: шаблоны "GET /{code}" и "GET /api/links/{code}" не конфликтуют —
// ServeMux выбирает более специфичный.

// LinkResponse — JSON-представление ссылки в ответах API.
type LinkResponse struct {
	Code     string `json:"code"`
	URL      string `json:"url"`
	ShortURL string `json:"short_url"`
	Hits     int64  `json:"hits"`
}

// NewHandler собирает HTTP-обработчик API.
func NewHandler(svc *Service) http.Handler {
	// TODO: реализуй
	return http.NewServeMux()
}
