// Упражнение 19.3 — Repository + in-memory реализация + сервис (решение)
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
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
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id int) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	List(ctx context.Context) ([]User, error)
}

// MemoryRepo — in-memory реализация UserRepository.
//
// Храним User по значению: map[int]User. Это автоматически даёт «копии»
// при записи и чтении — внешний код не может изменить данные хранилища
// через указатель.
type MemoryRepo struct {
	mu      sync.RWMutex
	byID    map[int]User
	byEmail map[string]int // индекс email → ID, как UNIQUE-индекс в БД
	nextID  int
}

// NewMemoryRepo создаёт пустое хранилище.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		byID:    make(map[int]User),
		byEmail: make(map[string]int),
		nextID:  1,
	}
}

// Create сохраняет пользователя и присваивает ему ID.
func (r *MemoryRepo) Create(ctx context.Context, u *User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, taken := r.byEmail[u.Email]; taken {
		return ErrDuplicateEmail
	}
	u.ID = r.nextID
	r.nextID++
	r.byID[u.ID] = *u // копия
	r.byEmail[u.Email] = u.ID
	return nil
}

// GetByID ищет пользователя по ID.
func (r *MemoryRepo) GetByID(ctx context.Context, id int) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// GetByEmail ищет пользователя по email.
func (r *MemoryRepo) GetByEmail(ctx context.Context, email string) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byEmail[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return r.byID[id], nil
}

// List возвращает всех пользователей по возрастанию ID.
// ID выдаются подряд и не удаляются, поэтому достаточно пройти от 1 до nextID.
func (r *MemoryRepo) List(ctx context.Context) ([]User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]User, 0, len(r.byID))
	for id := 1; id < r.nextID; id++ {
		if u, ok := r.byID[id]; ok {
			res = append(res, u)
		}
	}
	return res, nil
}

// Service — слой бизнес-логики. Зависит только от интерфейса.
type Service struct {
	repo UserRepository
}

// NewService — конструктор с явной зависимостью.
func NewService(repo UserRepository) *Service {
	return &Service{repo: repo}
}

// Register регистрирует нового пользователя.
func (s *Service) Register(ctx context.Context, name, email string) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return User{}, ErrEmptyName
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return User{}, fmt.Errorf("%w: %q", ErrInvalidEmail, email)
	}

	u := User{Name: name, Email: email}
	// Проверку уникальности делегируем хранилищу: проверка «сначала Get,
	// потом Create» в конкурентной среде даёт гонку (два запроса одновременно
	// увидят, что email свободен). В настоящей БД это делает UNIQUE-индекс.
	if err := s.repo.Create(ctx, &u); err != nil {
		return User{}, fmt.Errorf("register user: %w", err)
	}
	return u, nil
}

func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	return ok && local != "" && domain != "" && !strings.Contains(domain, "@")
}
