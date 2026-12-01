// Упражнение 19.3 — Repository + in-memory реализация + сервис
//
// Классическая трёхслойная схема: handler → service → repository.
// Сервис знает только ИНТЕРФЕЙС хранилища, поэтому в проде ему передают
// PostgresRepo, а в тестах — MemoryRepo.
//
// Часть 1. MemoryRepo — потокобезопасная in-memory реализация UserRepository:
//   - Create присваивает пользователю следующий ID (1, 2, 3, ...) и записывает
//     его в u.ID; если email уже занят — ErrDuplicateEmail (сравнение точное:
//     нормализацией занимается сервис).
//   - GetByID / GetByEmail возвращают КОПИЮ пользователя или ErrNotFound.
//   - List возвращает всех пользователей, отсортированных по ID.
//   - Все методы в начале проверяют ctx.Err() и возвращают её, если контекст
//     отменён (так ведут себя настоящие драйверы БД).
//   - Хранилище хранит копии: изменение *User после Create не должно влиять
//     на сохранённые данные.
//
// Часть 2. Service.Register(ctx, name, email) — бизнес-правила:
//   - name обрезается от пробелов; пустое имя — ErrEmptyName;
//   - email обрезается и приводится к нижнему регистру;
//   - email валиден, если в нём ровно одна '@', и до неё, и после неё есть
//     хотя бы один символ, иначе ErrInvalidEmail;
//   - ошибки хранилища возвращаются ОБЁРНУТЫМИ (fmt.Errorf("...: %w", err)),
//     чтобы errors.Is продолжал работать.
//
// Подсказка: sync.RWMutex; map[int]User и map[string]int (email → id) для
// быстрого поиска; slices.SortFunc или просто обход ID от 1 до next.
package repository

import (
	"context"
	"errors"
)

// User — доменная сущность.
type User struct {
	ID    int
	Name  string
	Email string
}

// Ошибки слоя хранения и бизнес-логики.
var (
	ErrNotFound       = errors.New("not found")
	ErrDuplicateEmail = errors.New("email already taken")
	ErrEmptyName      = errors.New("name is empty")
	ErrInvalidEmail   = errors.New("invalid email")
)

// UserRepository — интерфейс хранилища пользователей.
// Объявлен там, где используется (в пакете сервиса), — идиома Go.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id int) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	List(ctx context.Context) ([]User, error)
}

// MemoryRepo — in-memory реализация UserRepository.
type MemoryRepo struct {
	// TODO: добавь поля (мьютекс, карты, счётчик ID)
}

// NewMemoryRepo создаёт пустое хранилище.
func NewMemoryRepo() *MemoryRepo {
	// TODO: реализуй
	return &MemoryRepo{}
}

// Create сохраняет пользователя и присваивает ему ID.
func (r *MemoryRepo) Create(ctx context.Context, u *User) error {
	// TODO: реализуй
	return nil
}

// GetByID ищет пользователя по ID.
func (r *MemoryRepo) GetByID(ctx context.Context, id int) (User, error) {
	// TODO: реализуй
	return User{}, nil
}

// GetByEmail ищет пользователя по email.
func (r *MemoryRepo) GetByEmail(ctx context.Context, email string) (User, error) {
	// TODO: реализуй
	return User{}, nil
}

// List возвращает всех пользователей по возрастанию ID.
func (r *MemoryRepo) List(ctx context.Context) ([]User, error) {
	// TODO: реализуй
	return nil, nil
}

// Service — слой бизнес-логики.
type Service struct {
	// TODO: добавь зависимость от UserRepository
}

// NewService — конструктор: зависимость передаётся явно (constructor injection).
func NewService(repo UserRepository) *Service {
	// TODO: реализуй
	return &Service{}
}

// Register регистрирует нового пользователя.
func (s *Service) Register(ctx context.Context, name, email string) (User, error) {
	// TODO: реализуй
	return User{}, nil
}
