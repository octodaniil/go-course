package transfer

import (
	"errors"
	"sync"
	"testing"
)

func newTestStore() *Store {
	return NewStore(map[string]int64{"alice": 100, "bob": 50, "carol": 0})
}

func balance(t *testing.T, s *Store, id string) int64 {
	t.Helper()
	b, err := s.Balance(id)
	if err != nil {
		t.Fatalf("Balance(%q): неожиданная ошибка %v", id, err)
	}
	return b
}

func TestWithTxCommit(t *testing.T) {
	s := newTestStore()
	err := s.WithTx(func(tx *Tx) error {
		v, err := tx.Get("alice")
		if err != nil {
			return err
		}
		return tx.Set("alice", v+1)
	})
	if err != nil {
		t.Fatalf("WithTx вернула %v, ожидалось nil", err)
	}
	if got := balance(t, s, "alice"); got != 101 {
		t.Errorf("после успешной транзакции alice = %d, ожидалось 101", got)
	}
}

func TestWithTxRollback(t *testing.T) {
	s := newTestStore()
	boom := errors.New("boom")
	called := false
	err := s.WithTx(func(tx *Tx) error {
		called = true
		if err := tx.Set("alice", 0); err != nil {
			return err
		}
		// Внутри транзакции изменения видны...
		if v, _ := tx.Get("alice"); v != 0 {
			t.Errorf("внутри транзакции tx.Get должен видеть свои изменения: %d", v)
		}
		return boom
	})
	if !called {
		t.Fatal("WithTx не вызвала переданную функцию")
	}
	if !errors.Is(err, boom) {
		t.Errorf("WithTx должна вернуть ошибку функции, получили %v", err)
	}
	// ...а после отката — нет.
	if got := balance(t, s, "alice"); got != 100 {
		t.Errorf("после отката alice = %d, ожидалось 100", got)
	}
}

func TestTxUnknownAccount(t *testing.T) {
	s := newTestStore()
	called := false
	_ = s.WithTx(func(tx *Tx) error {
		called = true
		if _, err := tx.Get("mallory"); !errors.Is(err, ErrAccountNotFound) {
			t.Errorf("tx.Get(несуществующий) = %v, ожидалась ErrAccountNotFound", err)
		}
		if err := tx.Set("mallory", 1); !errors.Is(err, ErrAccountNotFound) {
			t.Errorf("tx.Set(несуществующий) = %v, ожидалась ErrAccountNotFound", err)
		}
		return nil
	})
	if !called {
		t.Fatal("WithTx не вызвала переданную функцию")
	}
	if _, err := s.Balance("mallory"); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("Balance(несуществующий) = %v, ожидалась ErrAccountNotFound", err)
	}
}

func TestTransfer(t *testing.T) {
	tests := []struct {
		name             string
		from, to         string
		amount           int64
		wantErr          error
		wantFrom, wantTo int64
	}{
		{"обычный перевод", "alice", "bob", 30, nil, 70, 80},
		{"весь баланс", "alice", "carol", 100, nil, 0, 100},
		{"недостаточно средств", "bob", "alice", 51, ErrInsufficientFunds, 50, 100},
		{"нулевая сумма", "alice", "bob", 0, ErrInvalidAmount, 100, 50},
		{"отрицательная сумма", "alice", "bob", -10, ErrInvalidAmount, 100, 50},
		{"самому себе", "alice", "alice", 10, ErrSameAccount, 100, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore()
			err := Transfer(s, tt.from, tt.to, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Transfer(%s→%s, %d) = %v, ожидалось %v", tt.from, tt.to, tt.amount, err, tt.wantErr)
			}
			if got := balance(t, s, tt.from); got != tt.wantFrom {
				t.Errorf("баланс %s = %d, ожидалось %d", tt.from, got, tt.wantFrom)
			}
			if got := balance(t, s, tt.to); got != tt.wantTo {
				t.Errorf("баланс %s = %d, ожидалось %d", tt.to, got, tt.wantTo)
			}
		})
	}
}

func TestTransferToMissingAccountRollsBack(t *testing.T) {
	s := newTestStore()
	err := Transfer(s, "alice", "mallory", 40)
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("Transfer на несуществующий счёт = %v, ожидалась ErrAccountNotFound", err)
	}
	// Списание с alice должно быть откатано.
	if got := balance(t, s, "alice"); got != 100 {
		t.Errorf("после неудачного перевода alice = %d, ожидалось 100 (деньги не должны пропасть)", got)
	}
}

func TestTransferConcurrent(t *testing.T) {
	s := NewStore(map[string]int64{"a": 1000, "b": 1000, "c": 1000})
	if s == nil {
		t.Fatal("NewStore вернула nil")
	}
	accounts := []string{"a", "b", "c"}
	var wg sync.WaitGroup
	for i := range 300 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			from := accounts[i%3]
			to := accounts[(i+1)%3]
			_ = Transfer(s, from, to, int64(i%7+1))
		}()
	}
	wg.Wait()
	var total int64
	for _, id := range accounts {
		b := balance(t, s, id)
		if b < 0 {
			t.Errorf("баланс %s ушёл в минус: %d", id, b)
		}
		total += b
	}
	if total != 3000 {
		t.Errorf("сумма балансов после конкурентных переводов = %d, ожидалось 3000", total)
	}
}
