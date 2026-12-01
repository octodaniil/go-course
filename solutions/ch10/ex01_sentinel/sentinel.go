// Упражнение 10.1 — Sentinel-ошибки (эталонное решение)
package sentinel

import (
	"errors"
	"fmt"
)

// Sentinel-ошибки — часть публичного API пакета: вызывающий код сравнивает
// с ними через errors.Is. Текст — со строчной буквы и без точки в конце:
// ошибки часто склеиваются в цепочку "a: b: c".
var (
	ErrNotFound = errors.New("not found")
	ErrEmptyKey = errors.New("empty key")
	ErrReadOnly = errors.New("store is read-only")
)

// Store — простое хранилище ключ-значение.
type Store struct {
	data     map[string]string
	readOnly bool
}

// NewStore создаёт пустое хранилище.
func NewStore() *Store {
	return &Store{data: make(map[string]string)}
}

// Get возвращает значение по ключу.
func (s *Store) Get(key string) (string, error) {
	if key == "" {
		// Возвращаем sentinel как есть — контекст тут нечего добавить.
		return "", ErrEmptyKey
	}
	v, ok := s.data[key]
	if !ok {
		// %w оборачивает ErrNotFound: текст содержит контекст (какой ключ),
		// а errors.Is(err, ErrNotFound) по-прежнему возвращает true.
		return "", fmt.Errorf("get %q: %w", key, ErrNotFound)
	}
	return v, nil
}

// Set записывает значение.
func (s *Store) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}
	if s.readOnly {
		return fmt.Errorf("set %q: %w", key, ErrReadOnly)
	}
	s.data[key] = value
	return nil
}

// Delete удаляет ключ. Удаление отсутствующего ключа — ошибка ErrNotFound.
func (s *Store) Delete(key string) error {
	if key == "" {
		return ErrEmptyKey
	}
	if s.readOnly {
		return fmt.Errorf("delete %q: %w", key, ErrReadOnly)
	}
	if _, ok := s.data[key]; !ok {
		return fmt.Errorf("delete %q: %w", key, ErrNotFound)
	}
	delete(s.data, key)
	return nil
}

// Freeze переводит хранилище в режим только для чтения.
func (s *Store) Freeze() { s.readOnly = true }

// GetOr возвращает значение или def, если ключа нет. Другие ошибки
// (например, пустой ключ) пробрасываются: «проглатываем» только ту ошибку,
// которую ожидаем и умеем обработать.
func (s *Store) GetOr(key, def string) (string, error) {
	v, err := s.Get(key)
	if errors.Is(err, ErrNotFound) {
		return def, nil
	}
	return v, err
}
