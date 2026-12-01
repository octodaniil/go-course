package shortener

import (
	"encoding/json"
	"errors"
	"net/http"
)

// LinkResponse — JSON-представление ссылки в ответах API.
type LinkResponse struct {
	Code     string `json:"code"`
	URL      string `json:"url"`
	ShortURL string `json:"short_url"`
	Hits     int64  `json:"hits"`
}

type createRequest struct {
	URL  string `json:"url"`
	Code string `json:"code"`
}

type api struct {
	svc *Service
}

// NewHandler собирает HTTP-обработчик API.
func NewHandler(svc *Service) http.Handler {
	a := &api{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", a.create)
	mux.HandleFunc("GET /api/links/{code}", a.stats)
	mux.HandleFunc("DELETE /api/links/{code}", a.delete)
	mux.HandleFunc("GET /{code}", a.redirect)
	return mux
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	l, err := a.svc.Shorten(r.Context(), req.URL, req.Code)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toResponse(r, l))
}

func (a *api) stats(w http.ResponseWriter, r *http.Request) {
	l, err := a.svc.Stats(r.Context(), r.PathValue("code"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toResponse(r, l))
}

func (a *api) delete(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Delete(r.Context(), r.PathValue("code")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) redirect(w http.ResponseWriter, r *http.Request) {
	target, err := a.svc.Resolve(r.Context(), r.PathValue("code"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	// 302, а не 301: постоянный редирект браузер кэширует, и следующие
	// переходы не дойдут до сервера — статистика перестанет считаться.
	http.Redirect(w, r, target, http.StatusFound)
}

func toResponse(r *http.Request, l Link) LinkResponse {
	return LinkResponse{
		Code:     l.Code,
		URL:      l.URL,
		ShortURL: "http://" + r.Host + "/" + l.Code,
		Hits:     l.Hits,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidURL), errors.Is(err, ErrInvalidCode):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrCodeTaken):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
