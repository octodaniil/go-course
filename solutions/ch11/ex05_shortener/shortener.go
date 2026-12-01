// Упражнение 11.5 — internal-пакет и публичный API (эталонное решение)
package shortener

import (
	"errors"
	"fmt"
	"sync"

	// Импорт internal-пакета разрешён: shortener — родитель каталога internal.
	"gocourse/solutions/ch11/ex05_shortener/internal/base62"
)

// FirstID — первый выдаваемый идентификатор. Начинаем не с 1, чтобы коды
// были не слишком короткими и не выглядели как «1», «2», «3».
const FirstID = 100000

var (
	ErrEmptyURL = errors.New("empty url")
	ErrNotFound = errors.New("code not found")
)

// Shortener выдаёт короткие коды для URL. Наружу видно только поведение;
// то, что коды — это base62 от счётчика, — деталь реализации, спрятанная
// в internal/.
type Shortener struct {
	mu     sync.Mutex
	nextID uint64
	byURL  map[string]string
	byID   map[uint64]string
}

// New создаёт сокращатель.
func New() *Shortener {
	return &Shortener{
		nextID: FirstID,
		byURL:  make(map[string]string),
		byID:   make(map[uint64]string),
	}
}

// Shorten возвращает код для url. Один и тот же url всегда получает один
// и тот же код.
func (s *Shortener) Shorten(url string) (string, error) {
	if url == "" {
		return "", ErrEmptyURL
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if code, ok := s.byURL[url]; ok {
		return code, nil
	}
	id := s.nextID
	s.nextID++
	code := base62.Encode(id)
	s.byURL[url] = code
	s.byID[id] = url
	return code, nil
}

// Resolve возвращает url по коду.
func (s *Shortener) Resolve(code string) (string, error) {
	id, err := base62.Decode(code)
	if err != nil {
		// Наружу отдаём ошибку своего пакета: ошибки internal-пакета не
		// часть нашего API. Исходную причину сохраняем во втором %w.
		return "", fmt.Errorf("resolve %q: %w (%w)", code, ErrNotFound, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	url, ok := s.byID[id]
	if !ok {
		return "", fmt.Errorf("resolve %q: %w", code, ErrNotFound)
	}
	return url, nil
}

// Len — число сохранённых ссылок.
func (s *Shortener) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

// CodeFor — публичная обёртка над internal-кодировщиком (нужна тестам и
// тем, кто хочет предсказать код по номеру).
func CodeFor(id uint64) string { return base62.Encode(id) }

// IDFor — обратное преобразование.
func IDFor(code string) (uint64, error) { return base62.Decode(code) }
