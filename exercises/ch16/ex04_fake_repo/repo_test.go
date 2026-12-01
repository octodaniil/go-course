package repo

import (
	"errors"
	"sync"
	"testing"
)

// Проверка на этапе компиляции: MemoryRepo реализует UserRepo.
var _ UserRepo = (*MemoryRepo)(nil)

// stubRepo — заглушка: возвращает заданные ошибки и считает вызовы (spy).
type stubRepo struct {
	findErr   error
	saveErr   error
	found     User
	findCalls int
	saveCalls int
}

func (s *stubRepo) FindByEmail(email string) (User, error) {
	s.findCalls++
	if s.findErr != nil {
		return User{}, s.findErr
	}
	return s.found, nil
}

func (s *stubRepo) Save(u User) (User, error) {
	s.saveCalls++
	if s.saveErr != nil {
		return User{}, s.saveErr
	}
	u.ID = 100
	return u, nil
}

func TestMemoryRepo(t *testing.T) {
	r := NewMemoryRepo()
	if _, err := r.FindByEmail("a@b.c"); !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByEmail в пустом репозитории: ошибка %v, ожидалось ErrNotFound", err)
	}
	u1, err := r.Save(User{Name: "Ann", Email: "ann@x.io"})
	if err != nil || u1.ID != 1 {
		t.Fatalf("первый Save = (%+v, %v), ожидался ID 1", u1, err)
	}
	u2, _ := r.Save(User{Name: "Bob", Email: "bob@x.io"})
	if u2.ID != 2 {
		t.Errorf("второй Save: ID = %d, ожидалось 2", u2.ID)
	}
	got, err := r.FindByEmail("bob@x.io")
	if err != nil || got != u2 {
		t.Errorf("FindByEmail(bob) = (%+v, %v), ожидалось (%+v, nil)", got, err, u2)
	}
}

func TestMemoryRepoConcurrent(t *testing.T) {
	r := NewMemoryRepo()
	var wg sync.WaitGroup
	ids := make(chan int, 100)
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u, _ := r.Save(User{Name: "u", Email: string(rune('a'+i%26)) + "@x" + string(rune('a'+i/26))})
			ids <- u.ID
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[int]bool{}
	for id := range ids {
		if seen[id] || id < 1 || id > 100 {
			t.Fatalf("некорректный или повторный ID %d при конкурентных Save", id)
		}
		seen[id] = true
	}
}

func TestRegister(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	u, err := svc.Register("  Ann  ", "  Ann@Example.COM ")
	if err != nil {
		t.Fatalf("Register: неожиданная ошибка %v", err)
	}
	want := User{ID: 1, Name: "Ann", Email: "ann@example.com"}
	if u != want {
		t.Errorf("Register = %+v, ожидалось %+v", u, want)
	}
	if _, err := svc.Register("Другая Ann", "ANN@example.com"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("повторная регистрация email: ошибка %v, ожидалось ErrDuplicate", err)
	}
	u2, err := svc.Register("Bob", "bob@example.com")
	if err != nil || u2.ID != 2 {
		t.Errorf("Register(Bob) = (%+v, %v), ожидался ID 2", u2, err)
	}
}

func TestRegisterInvalid(t *testing.T) {
	tests := []struct {
		name, userName, email string
	}{
		{"пустое имя", "", "a@b.c"},
		{"имя из пробелов", "   ", "a@b.c"},
		{"нет @", "Ann", "ann.example.com"},
		{"два @", "Ann", "a@b@c"},
		{"пусто до @", "Ann", "@example.com"},
		{"пусто после @", "Ann", "ann@"},
		{"пустой email", "Ann", "  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &stubRepo{findErr: ErrNotFound}
			_, err := NewService(stub).Register(tt.userName, tt.email)
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("Register(%q, %q): ошибка %v, ожидалось ErrInvalid", tt.userName, tt.email, err)
			}
			if stub.findCalls+stub.saveCalls != 0 {
				t.Errorf("для невалидных данных было обращение к хранилищу (find=%d, save=%d)", stub.findCalls, stub.saveCalls)
			}
		})
	}
}

func TestRegisterRepoErrors(t *testing.T) {
	errDB := errors.New("соединение с БД потеряно")

	t.Run("ошибка поиска", func(t *testing.T) {
		stub := &stubRepo{findErr: errDB}
		_, err := NewService(stub).Register("Ann", "a@b.c")
		if !errors.Is(err, errDB) {
			t.Errorf("ошибка %v, ожидалась обёртка над ошибкой хранилища", err)
		}
		if stub.saveCalls != 0 {
			t.Error("после ошибки поиска Save вызываться не должен")
		}
	})

	t.Run("ошибка сохранения", func(t *testing.T) {
		stub := &stubRepo{findErr: ErrNotFound, saveErr: errDB}
		_, err := NewService(stub).Register("Ann", "a@b.c")
		if !errors.Is(err, errDB) {
			t.Errorf("ошибка %v, ожидалась обёртка над ошибкой Save", err)
		}
	})

	t.Run("найден в хранилище", func(t *testing.T) {
		stub := &stubRepo{found: User{ID: 5, Email: "a@b.c"}}
		_, err := NewService(stub).Register("Ann", "a@b.c")
		if !errors.Is(err, ErrDuplicate) {
			t.Errorf("ошибка %v, ожидалось ErrDuplicate", err)
		}
		if stub.saveCalls != 0 {
			t.Error("для дубликата Save вызываться не должен")
		}
	})

	t.Run("успех через stub", func(t *testing.T) {
		stub := &stubRepo{findErr: ErrNotFound}
		u, err := NewService(stub).Register("Ann", "a@b.c")
		if err != nil || u.ID != 100 {
			t.Errorf("Register = (%+v, %v), ожидался результат Save с ID 100", u, err)
		}
		if stub.saveCalls != 1 {
			t.Errorf("Save вызван %d раз, ожидалось 1", stub.saveCalls)
		}
	})
}
