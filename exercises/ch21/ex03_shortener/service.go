package shortener

import "context"

// Этап 2. Service — бизнес-логика.
//
// NewService(store, gen): gen генерирует случайный код; если gen == nil,
// используй генератор по умолчанию — 7 случайных символов [A-Za-z0-9] из
// crypto/rand (math/rand предсказуем: по одному коду можно угадать следующие).
//
// Shorten(ctx, rawURL, customCode):
//   - rawURL обрезается от пробелов; валиден, если url.Parse без ошибки,
//     схема http или https, непустой Host и длина не больше 2048 —
//     иначе ErrInvalidURL (обёрнутая — с пояснением);
//   - customCode == "" — код генерируется; при коллизии (ErrCodeTaken от
//     хранилища) — повторить, максимум 5 попыток, затем ошибка;
//   - customCode != "" — должен состоять из [A-Za-z0-9_-], длина 3..32,
//     иначе ErrInvalidCode; занятый — ErrCodeTaken.
//
// Resolve(ctx, code) — возвращает URL и увеличивает счётчик переходов.
// Stats(ctx, code)   — возвращает Link без изменения счётчика.
// Delete(ctx, code)  — удаляет ссылку.
//
// Подсказка: проверка «занят ли код» должна делаться АТОМАРНО в Save, а не
// отдельным Get перед Save — иначе два конкурентных запроса оба увидят, что
// код свободен.

const (
	maxURLLen      = 2048
	defaultCodeLen = 7
	maxAttempts    = 5
)

// Service — бизнес-логика сокращателя ссылок.
type Service struct {
	// TODO: добавь поля
}

// NewService создаёт сервис.
func NewService(store Store, gen func() string) *Service {
	// TODO: реализуй
	return &Service{}
}

// Shorten создаёт короткую ссылку.
func (s *Service) Shorten(ctx context.Context, rawURL, customCode string) (Link, error) {
	// TODO: реализуй
	return Link{}, nil
}

// Resolve возвращает исходный URL и учитывает переход.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Stats возвращает информацию о ссылке.
func (s *Service) Stats(ctx context.Context, code string) (Link, error) {
	// TODO: реализуй
	return Link{}, nil
}

// Delete удаляет ссылку.
func (s *Service) Delete(ctx context.Context, code string) error {
	// TODO: реализуй
	return nil
}
