// Упражнение 16.4 — Сервис, хранилище-интерфейс и fake (решение)
package repo

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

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
// Fake — настоящая рабочая реализация, просто упрощённая: она ведёт себя
// как база (уникальные ID, поиск), поэтому тесты сервиса с ней проверяют
// реальный сценарий, а не набор заранее заданных ответов.
type MemoryRepo struct {
	mu      sync.Mutex
	nextID  int
	byEmail map[string]User
}

// NewMemoryRepo создаёт пустое хранилище.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{nextID: 1, byEmail: make(map[string]User)}
}

// FindByEmail ищет пользователя по email.
func (r *MemoryRepo) FindByEmail(email string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byEmail[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// Save сохраняет пользователя и присваивает ему ID.
func (r *MemoryRepo) Save(u User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u.ID = r.nextID
	r.nextID++
	r.byEmail[u.Email] = u
	return u, nil
}

// Service — сервис регистрации.
// Зависимость — интерфейс, переданный в конструктор (dependency injection):
// сервис не знает, база там, память или заглушка из теста.
type Service struct {
	repo UserRepo
}

// NewService создаёт сервис поверх хранилища.
func NewService(repo UserRepo) *Service { return &Service{repo: repo} }

// Register регистрирует нового пользователя.
func (s *Service) Register(name, email string) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	// Валидация до любых обращений к хранилищу: дешёвые проверки — первыми.
	if name == "" {
		return User{}, fmt.Errorf("register: пустое имя: %w", ErrInvalid)
	}
	if !validEmail(email) {
		return User{}, fmt.Errorf("register: email %q: %w", email, ErrInvalid)
	}

	_, err := s.repo.FindByEmail(email)
	switch {
	case err == nil:
		return User{}, fmt.Errorf("register: %s: %w", email, ErrDuplicate)
	case errors.Is(err, ErrNotFound):
		// ожидаемый случай: такого пользователя ещё нет
	default:
		return User{}, fmt.Errorf("register: поиск %s: %w", email, err)
	}

	u, err := s.repo.Save(User{Name: name, Email: email})
	if err != nil {
		return User{}, fmt.Errorf("register: сохранение: %w", err)
	}
	return u, nil
}

// validEmail — нарочито простая проверка: ровно один '@' и непустые части.
func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	return ok && local != "" && domain != "" && !strings.Contains(domain, "@")
}
