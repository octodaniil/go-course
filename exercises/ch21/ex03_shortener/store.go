// Итоговый проект 21.3 — Сервис коротких ссылок (URL shortener)
//
// Полное ТЗ — в главе 21, раздел «Проект 3». Проект разбит на три слоя,
// каждый в своём файле:
//
//	store.go   — Store (интерфейс) и MemoryStore (in-memory реализация);
//	service.go — Service: валидация, генерация кодов, бизнес-правила;
//	handler.go — HTTP API поверх Service.
//
// Этап 1 (этот файл). MemoryStore — потокобезопасное хранилище ссылок:
//   - Save: ErrCodeTaken, если код уже есть;
//   - Get / IncrementHits / Delete: ErrNotFound, если кода нет.
package shortener

import (
	"context"
	"errors"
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

// Store — хранилище ссылок. В проде это была бы PostgreSQL или Redis.
type Store interface {
	Save(ctx context.Context, l Link) error
	Get(ctx context.Context, code string) (Link, error)
	IncrementHits(ctx context.Context, code string) error
	Delete(ctx context.Context, code string) error
}

// MemoryStore — in-memory реализация Store.
type MemoryStore struct {
	// TODO: добавь поля
}

// NewMemoryStore создаёт пустое хранилище.
func NewMemoryStore() *MemoryStore {
	// TODO: реализуй
	return &MemoryStore{}
}

// Save сохраняет новую ссылку.
func (s *MemoryStore) Save(ctx context.Context, l Link) error {
	// TODO: реализуй
	return nil
}

// Get возвращает ссылку по коду.
func (s *MemoryStore) Get(ctx context.Context, code string) (Link, error) {
	// TODO: реализуй
	return Link{}, nil
}

// IncrementHits увеличивает счётчик переходов.
func (s *MemoryStore) IncrementHits(ctx context.Context, code string) error {
	// TODO: реализуй
	return nil
}

// Delete удаляет ссылку.
func (s *MemoryStore) Delete(ctx context.Context, code string) error {
	// TODO: реализуй
	return nil
}
