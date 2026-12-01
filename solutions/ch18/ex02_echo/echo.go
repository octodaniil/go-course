// Упражнение 18.2 — JSON echo: чтение запроса и JSON-ответы (решение)
package echo

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"
)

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
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "разрешён только POST")
		return
	}

	// ParseMediaType отделяет тип от параметров и приводит его к нижнему регистру.
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "ожидается Content-Type: application/json")
		return
	}

	var req Request
	if err := decodeJSON(w, r, &req); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeError(w, http.StatusRequestEntityTooLarge, "тело больше 1 КБ")
			return
		}
		writeError(w, http.StatusBadRequest, "некорректный JSON: "+err.Error())
		return
	}

	// Синтаксически запрос верен — теперь бизнес-валидация (422).
	if req.Repeat == 0 {
		req.Repeat = 1
	}
	switch {
	case req.Message == "":
		writeError(w, http.StatusUnprocessableEntity, "message не должен быть пустым")
		return
	case req.Repeat < 0 || req.Repeat > 5:
		writeError(w, http.StatusUnprocessableEntity, "repeat должен быть от 1 до 5")
		return
	}

	echo := strings.TrimSuffix(strings.Repeat(req.Message+" ", req.Repeat), " ")
	writeJSON(w, http.StatusOK, Response{Echo: echo, Length: utf8.RuneCountInString(echo)})
}

// decodeJSON строго читает ровно один JSON-объект из тела, не больше MaxBodyBytes.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// MaxBytesReader вернёт *http.MaxBytesError при превышении лимита и
	// попросит сервер закрыть соединение — клиент не сможет «залить» гигабайт.
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Второй Decode должен упереться в конец потока.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return err
		}
		return errors.New("после JSON-объекта есть лишние данные")
	}
	return nil
}

// writeJSON сериализует v и отправляет его с нужным статусом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	// Сначала кодируем в память: если Marshal упадёт, мы ещё можем ответить 500.
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("writeJSON: %v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}

// writeError отправляет {"error": msg}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
