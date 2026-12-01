package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

// Компилятор проверит, что MemoryRepo реализует UserRepository.
var _ UserRepository = (*MemoryRepo)(nil)

func TestMemoryRepoCreateGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}

	u := &User{Name: "Аня", Email: "anya@example.com"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: неожиданная ошибка %v", err)
	}
	if u.ID != 1 {
		t.Errorf("первый пользователь должен получить ID 1, получил %d", u.ID)
	}
	u2 := &User{Name: "Боря", Email: "borya@example.com"}
	if err := repo.Create(ctx, u2); err != nil {
		t.Fatalf("Create: неожиданная ошибка %v", err)
	}
	if u2.ID != 2 {
		t.Errorf("второй пользователь должен получить ID 2, получил %d", u2.ID)
	}

	got, err := repo.GetByID(ctx, 1)
	if err != nil || got != *u {
		t.Errorf("GetByID(1) = %+v, %v; ожидалось %+v, nil", got, err, *u)
	}
	got, err = repo.GetByEmail(ctx, "borya@example.com")
	if err != nil || got != *u2 {
		t.Errorf("GetByEmail = %+v, %v; ожидалось %+v, nil", got, err, *u2)
	}

	if _, err := repo.GetByID(ctx, 100); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetByID(100): ошибка %v, ожидалась ErrNotFound", err)
	}
	if _, err := repo.GetByEmail(ctx, "nobody@example.com"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetByEmail(нет такого): ошибка %v, ожидалась ErrNotFound", err)
	}
	if err := repo.Create(ctx, &User{Name: "Клон", Email: "anya@example.com"}); !errors.Is(err, ErrDuplicateEmail) {
		t.Errorf("Create с занятым email: ошибка %v, ожидалась ErrDuplicateEmail", err)
	}
}

func TestMemoryRepoIsolation(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}
	u := &User{Name: "Аня", Email: "anya@example.com"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Изменение объекта после сохранения не должно менять данные в хранилище.
	u.Name = "Хакер"
	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "Аня" {
		t.Errorf("хранилище должно хранить копию: Name = %q, ожидалось %q", got.Name, "Аня")
	}
}

func TestMemoryRepoList(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}
	for i := range 5 {
		if err := repo.Create(ctx, &User{Name: fmt.Sprint("u", i), Email: fmt.Sprintf("u%d@x.io", i)}); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 5 {
		t.Fatalf("List вернул %d пользователей, ожидалось 5", len(list))
	}
	for i, u := range list {
		if u.ID != i+1 {
			t.Errorf("List должен быть отсортирован по ID: позиция %d содержит ID %d", i, u.ID)
		}
	}
}

func TestMemoryRepoContext(t *testing.T) {
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := repo.Create(ctx, &User{Name: "a", Email: "a@b.c"}); !errors.Is(err, context.Canceled) {
		t.Errorf("Create с отменённым контекстом: ошибка %v, ожидалась context.Canceled", err)
	}
}

func TestMemoryRepoConcurrent(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = repo.Create(ctx, &User{Name: "u", Email: fmt.Sprintf("u%d@x.io", i)})
			_, _ = repo.List(ctx)
		}()
	}
	wg.Wait()
	list, _ := repo.List(ctx)
	if len(list) != 50 {
		t.Errorf("после 50 конкурентных Create в хранилище %d записей", len(list))
	}
}

func TestServiceRegister(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepo()
	if repo == nil {
		t.Fatal("NewMemoryRepo вернула nil")
	}
	svc := NewService(repo)
	if svc == nil {
		t.Fatal("NewService вернула nil")
	}

	u, err := svc.Register(ctx, "  Аня  ", "  Anya@Example.COM ")
	if err != nil {
		t.Fatalf("Register: неожиданная ошибка %v", err)
	}
	want := User{ID: 1, Name: "Аня", Email: "anya@example.com"}
	if u != want {
		t.Errorf("Register = %+v, ожидалось %+v (имя обрезано, email обрезан и в нижнем регистре)", u, want)
	}

	tests := []struct {
		name, userName, email string
		wantErr               error
	}{
		{"пустое имя", "   ", "a@b.io", ErrEmptyName},
		{"нет @", "Боря", "borya.example.com", ErrInvalidEmail},
		{"нет домена", "Боря", "borya@", ErrInvalidEmail},
		{"нет локальной части", "Боря", "@example.com", ErrInvalidEmail},
		{"дубликат в другом регистре", "Аня 2", "ANYA@example.com", ErrDuplicateEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(ctx, tt.userName, tt.email)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Register(%q, %q): ошибка %v, ожидалась %v", tt.userName, tt.email, err, tt.wantErr)
			}
		})
	}
}

// fakeRepo — подделка, которая всегда возвращает ошибку. Сервис должен
// пробрасывать ошибки хранилища, обернув их (а не теряя).
type fakeRepo struct{ err error }

func (f fakeRepo) Create(context.Context, *User) error              { return f.err }
func (f fakeRepo) GetByID(context.Context, int) (User, error)       { return User{}, f.err }
func (f fakeRepo) GetByEmail(context.Context, string) (User, error) { return User{}, f.err }
func (f fakeRepo) List(context.Context) ([]User, error)             { return nil, f.err }

func TestServiceWrapsRepoErrors(t *testing.T) {
	boom := errors.New("диск сгорел")
	svc := NewService(fakeRepo{err: boom})
	if svc == nil {
		t.Fatal("NewService вернула nil")
	}
	_, err := svc.Register(context.Background(), "Аня", "anya@example.com")
	if !errors.Is(err, boom) {
		t.Errorf("Register должен оборачивать ошибку хранилища: получили %v", err)
	}
}
