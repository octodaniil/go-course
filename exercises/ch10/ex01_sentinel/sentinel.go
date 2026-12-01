// Упражнение 10.1 — Sentinel-ошибки
//
// Реализуй простое хранилище ключ-значение, которое сообщает о проблемах
// через заранее объявленные sentinel-ошибки (они уже объявлены ниже).
//
// Правила:
//   - пустой ключ в любом методе — вернуть ErrEmptyKey как есть;
//   - Get отсутствующего ключа — ошибка с текстом `get "<key>": not found`,
//     для которой errors.Is(err, ErrNotFound) == true;
//   - Delete отсутствующего ключа — `delete "<key>": not found`;
//   - после Freeze() методы Set и Delete возвращают
//     `set "<key>": store is read-only` / `delete "<key>": store is read-only`
//     (errors.Is(err, ErrReadOnly) == true), а Get продолжает работать;
//   - GetOr(key, def) — как Get, но если ключа нет, возвращает (def, nil).
//     Остальные ошибки (пустой ключ) пробрасывает.
//
// Подсказка: fmt.Errorf("get %q: %w", key, ErrNotFound) — %q добавит кавычки,
// %w обернёт ошибку так, что errors.Is её найдёт.
// Подсказка: map нужно создать в конструкторе — запись в nil-map паникует.
package sentinel

import "errors"

// Sentinel-ошибки пакета.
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
	// TODO: реализуй
	return &Store{}
}

// Get возвращает значение по ключу.
func (s *Store) Get(key string) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Set записывает значение.
func (s *Store) Set(key, value string) error {
	// TODO: реализуй
	return nil
}

// Delete удаляет ключ.
func (s *Store) Delete(key string) error {
	// TODO: реализуй
	return nil
}

// Freeze переводит хранилище в режим только для чтения.
func (s *Store) Freeze() {
	// TODO: реализуй
}

// GetOr возвращает значение или def, если ключа нет.
func (s *Store) GetOr(key, def string) (string, error) {
	// TODO: реализуй
	return "", nil
}
