// Итоговый проект 21.3 — Сервис коротких ссылок (решение)
package shortener

import (
	"context"
	"errors"
	"sync"
)

// Link — короткая ссылка.
type Link struct {
	Code string
	URL  string
	Hits int64
}

// Ошибки домена.
var (
	ErrNotFound    = errors.New("link not found")
	ErrCodeTaken   = errors.New("code already taken")
	ErrInvalidURL  = errors.New("invalid url")
	ErrInvalidCode = errors.New("invalid code")
)

// Store — хранилище ссылок.
type Store interface {
	Save(ctx context.Context, l Link) error
	Get(ctx context.Context, code string) (Link, error)
	IncrementHits(ctx context.Context, code string) error
	Delete(ctx context.Context, code string) error
}

// MemoryStore — in-memory реализация Store.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]Link
}

// NewMemoryStore создаёт пустое хранилище.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]Link)}
}

// Save сохраняет новую ссылку. Проверка и вставка — под одной блокировкой,
// это аналог INSERT с UNIQUE-ограничением в БД.
func (s *MemoryStore) Save(ctx context.Context, l Link) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[l.Code]; ok {
		return ErrCodeTaken
	}
	s.links[l.Code] = l
	return nil
}

// Get возвращает ссылку по коду.
func (s *MemoryStore) Get(ctx context.Context, code string) (Link, error) {
	if err := ctx.Err(); err != nil {
		return Link{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[code]
	if !ok {
		return Link{}, ErrNotFound
	}
	return l, nil
}

// IncrementHits увеличивает счётчик переходов (UPDATE ... SET hits = hits + 1).
func (s *MemoryStore) IncrementHits(ctx context.Context, code string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return ErrNotFound
	}
	l.Hits++
	s.links[code] = l
	return nil
}

// Delete удаляет ссылку.
func (s *MemoryStore) Delete(ctx context.Context, code string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[code]; !ok {
		return ErrNotFound
	}
	delete(s.links, code)
	return nil
}
