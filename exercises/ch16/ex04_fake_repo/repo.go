// Упражнение 16.4 — Сервис, хранилище-интерфейс и fake
//
// Сервис регистрации пользователей зависит не от конкретной базы данных,
// а от интерфейса UserRepo. Благодаря этому сервис можно тестировать без
// базы: подставить fake (рабочую упрощённую реализацию в памяти) или stub
// (заглушку, которая возвращает заранее заданные ответы, например ошибки).
//
// Часть 1. MemoryRepo — fake-реализация UserRepo в памяти:
//   - Save(u) присваивает пользователю ID (1, 2, 3, ... по порядку),
//     сохраняет и возвращает пользователя с ID;
//   - FindByEmail(email) возвращает пользователя или ошибку ErrNotFound;
//   - безопасна для конкурентного использования.
//
// Часть 2. Service.Register(name, email):
//  1. обрезает пробелы по краям name и email (strings.TrimSpace), email
//     приводит к нижнему регистру;
//  2. проверяет: name не пустое; email содержит ровно один '@', и до, и после
//     него есть хотя бы по символу. Иначе — ошибка, оборачивающая ErrInvalid
//     (в репозиторий при этом не обращаемся вовсе);
//  3. ищет пользователя по email: найден — ошибка, оборачивающая
//     ErrDuplicate; ErrNotFound — всё хорошо, идём дальше; ЛЮБАЯ другая
//     ошибка хранилища — вернуть её обёрнутой (errors.Is должен её находить);
//  4. сохраняет пользователя через Save и возвращает результат Save
//     (ошибку Save тоже оборачивает).
//
// В тесте есть свой stub-репозиторий (stubRepo), который умеет «ломаться»,
// и spy-проверка, что Save не вызывается для невалидных данных.
package repo

import "errors"

// Ошибки предметной области.
var (
	ErrNotFound  = errors.New("пользователь не найден")
	ErrDuplicate = errors.New("email уже зарегистрирован")
	ErrInvalid   = errors.New("некорректные данные")
)

// User — пользователь.
type User struct {
	ID    int
	Name  string
	Email string
}

// UserRepo — хранилище пользователей.
type UserRepo interface {
	FindByEmail(email string) (User, error)
	Save(u User) (User, error)
}

// MemoryRepo — хранилище в памяти (fake для тестов).
type MemoryRepo struct {
	// TODO: добавь поля
}

// NewMemoryRepo создаёт пустое хранилище.
func NewMemoryRepo() *MemoryRepo {
	// TODO: реализуй
	return &MemoryRepo{}
}

// FindByEmail ищет пользователя по email.
func (r *MemoryRepo) FindByEmail(email string) (User, error) {
	// TODO: реализуй
	return User{}, nil
}

// Save сохраняет пользователя и присваивает ему ID.
func (r *MemoryRepo) Save(u User) (User, error) {
	// TODO: реализуй
	return User{}, nil
}

// Service — сервис регистрации.
type Service struct {
	// TODO: добавь поля
}

// NewService создаёт сервис поверх хранилища.
func NewService(repo UserRepo) *Service {
	// TODO: реализуй
	return &Service{}
}

// Register регистрирует нового пользователя.
func (s *Service) Register(name, email string) (User, error) {
	// TODO: реализуй
	return User{}, nil
}
