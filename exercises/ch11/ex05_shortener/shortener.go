// Упражнение 11.5 — internal-пакет и публичный API
//
// Сервис коротких ссылок. Детали кодирования спрятаны в подпакете
// internal/base62 (его тоже нужно реализовать — см. internal/base62/base62.go).
// Каталог internal/ гарантирует, что никто вне ex05_shortener не начнёт
// зависеть от base62, и его можно будет менять без оглядки.
//
// Shortener (потокобезопасный):
//   - New() — коды выдаются по счётчику, начиная с FirstID: первый URL получает
//     base62.Encode(FirstID), второй — base62.Encode(FirstID+1) и т.д.;
//   - Shorten(url): пустой url -> ErrEmptyURL; повторный url -> тот же код;
//   - Resolve(code): исходный url; некорректный или неизвестный код -> ошибка,
//     для которой errors.Is(err, ErrNotFound) == true. Ошибку base62 наружу как
//     основную не отдавай — это деталь реализации;
//   - Len() — число сохранённых ссылок.
//
// CodeFor(id) и IDFor(code) — публичные обёртки над base62.Encode/Decode.
//
// Подсказка: внутри — две map (url->code и id->url) под sync.Mutex.
// Подсказка: fmt.Errorf("resolve %q: %w (%w)", code, ErrNotFound, err)
// оборачивает сразу две ошибки (Go 1.20+).
package shortener

import (
	"errors"
	"sync"

	"gocourse/exercises/ch11/ex05_shortener/internal/base62"
)

// FirstID — первый выдаваемый идентификатор.
const FirstID = 100000

var (
	ErrEmptyURL = errors.New("empty url")
	ErrNotFound = errors.New("code not found")
)

// Shortener выдаёт короткие коды для URL.
type Shortener struct {
	mu     sync.Mutex
	nextID uint64
	byURL  map[string]string
	byID   map[uint64]string
}

// New создаёт сокращатель.
func New() *Shortener {
	// TODO: реализуй
	return &Shortener{}
}

// Shorten возвращает код для url.
func (s *Shortener) Shorten(url string) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Resolve возвращает url по коду.
func (s *Shortener) Resolve(code string) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Len — число сохранённых ссылок.
func (s *Shortener) Len() int {
	// TODO: реализуй
	return 0
}

// CodeFor — публичная обёртка над base62.Encode.
func CodeFor(id uint64) string {
	return base62.Encode(id)
}

// IDFor — публичная обёртка над base62.Decode.
func IDFor(code string) (uint64, error) {
	return base62.Decode(code)
}
