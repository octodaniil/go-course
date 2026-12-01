// Упражнение 18.1 — Первый HTTP-хендлер (решение)
package hello

import (
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

const maxNameRunes = 50

// Hello отвечает приветствием.
func Hello(w http.ResponseWriter, r *http.Request) {
	// Сначала — проверка метода. Заголовок Allow обязателен для 405 по RFC 9110.
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Query() разбирает r.URL.RawQuery и раскодирует %XX — получаем готовую строку.
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = "мир"
	}
	// len(name) — байты; кириллическая буква занимает 2 байта. Считаем руны.
	if utf8.RuneCountInString(name) > maxNameRunes {
		http.Error(w, "слишком длинное имя", http.StatusBadRequest)
		return
	}

	// Заголовки — до записи тела: первый Write отправляет статус 200 и заголовки.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// Для HEAD сервер сам отбросит тело, но писать его безопасно.
	io.WriteString(w, "Привет, "+name+"!")
}
