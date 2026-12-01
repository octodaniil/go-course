package account

import (
	"errors"
	"slices"
	"testing"
)

func mustNew(t *testing.T, owner string) *Account {
	t.Helper()
	a, err := NewAccount(owner)
	if err != nil {
		t.Fatalf("NewAccount(%q) вернул ошибку: %v", owner, err)
	}
	if a == nil {
		t.Fatalf("NewAccount(%q) вернул nil", owner)
	}
	return a
}

func TestNewAccount(t *testing.T) {
	a := mustNew(t, "Аня")
	if a.Owner() != "Аня" {
		t.Errorf("Owner() = %q, ожидалось %q", a.Owner(), "Аня")
	}
	if a.Balance() != 0 {
		t.Errorf("баланс нового счёта = %d, ожидалось 0", a.Balance())
	}
	for _, bad := range []string{"", "   ", "\t"} {
		acc, err := NewAccount(bad)
		if !errors.Is(err, ErrEmptyOwner) {
			t.Errorf("NewAccount(%q): ошибка = %v, ожидалась ErrEmptyOwner", bad, err)
		}
		if acc != nil {
			t.Errorf("NewAccount(%q) при ошибке должен вернуть nil", bad)
		}
	}
}

func TestDepositWithdraw(t *testing.T) {
	a := mustNew(t, "Боря")

	if err := a.Deposit(10_000); err != nil {
		t.Fatalf("Deposit(10000) = %v, ожидалось nil", err)
	}
	if err := a.Withdraw(3_000); err != nil {
		t.Fatalf("Withdraw(3000) = %v, ожидалось nil", err)
	}
	if a.Balance() != 7_000 {
		t.Errorf("баланс = %d, ожидалось 7000", a.Balance())
	}

	tests := []struct {
		name    string
		op      func() error
		wantErr error
	}{
		{"Deposit(0)", func() error { return a.Deposit(0) }, ErrInvalidAmount},
		{"Deposit(-5)", func() error { return a.Deposit(-5) }, ErrInvalidAmount},
		{"Withdraw(0)", func() error { return a.Withdraw(0) }, ErrInvalidAmount},
		{"Withdraw(-1)", func() error { return a.Withdraw(-1) }, ErrInvalidAmount},
		{"Withdraw(больше баланса)", func() error { return a.Withdraw(7_001) }, ErrInsufficientFunds},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.op(); !errors.Is(err, tt.wantErr) {
				t.Errorf("%s: ошибка = %v, ожидалась %v", tt.name, err, tt.wantErr)
			}
			if a.Balance() != 7_000 {
				t.Errorf("после неудачной операции %s баланс = %d, ожидалось 7000", tt.name, a.Balance())
			}
		})
	}

	if err := a.Withdraw(7_000); err != nil {
		t.Errorf("Withdraw всего баланса = %v, ожидалось nil", err)
	}
	if a.Balance() != 0 {
		t.Errorf("баланс = %d, ожидалось 0", a.Balance())
	}
}

func TestHistory(t *testing.T) {
	a := mustNew(t, "Вера")
	_ = a.Deposit(500)
	_ = a.Withdraw(1_000) // ошибка: не попадает в историю
	_ = a.Withdraw(200)
	_ = a.Deposit(-1) // ошибка
	_ = a.Deposit(50)

	want := []int64{500, -200, 50}
	h := a.History()
	if !slices.Equal(h, want) {
		t.Fatalf("History() = %v, ожидалось %v", h, want)
	}
	h[0] = 999_999
	if got := a.History(); !slices.Equal(got, want) {
		t.Errorf("изменение возвращённого среза изменило историю счёта: %v", got)
	}
}

func TestTransfer(t *testing.T) {
	a := mustNew(t, "Аня")
	b := mustNew(t, "Боря")
	_ = a.Deposit(1_000)

	if err := Transfer(a, b, 400); err != nil {
		t.Fatalf("Transfer(a, b, 400) = %v, ожидалось nil", err)
	}
	if a.Balance() != 600 || b.Balance() != 400 {
		t.Errorf("после перевода балансы %d и %d, ожидалось 600 и 400", a.Balance(), b.Balance())
	}

	errCases := []struct {
		name     string
		from, to *Account
		amount   int64
		wantErr  error
	}{
		{"не хватает денег", a, b, 601, ErrInsufficientFunds},
		{"нулевая сумма", a, b, 0, ErrInvalidAmount},
		{"отрицательная сумма", b, a, -10, ErrInvalidAmount},
		{"сам себе", a, a, 10, ErrSameAccount},
	}
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			if err := Transfer(tt.from, tt.to, tt.amount); !errors.Is(err, tt.wantErr) {
				t.Errorf("Transfer: ошибка = %v, ожидалась %v", err, tt.wantErr)
			}
			if a.Balance() != 600 || b.Balance() != 400 {
				t.Errorf("после неудачного перевода балансы %d и %d, ожидалось 600 и 400", a.Balance(), b.Balance())
			}
		})
	}
	if got := b.History(); !slices.Equal(got, []int64{400}) {
		t.Errorf("история получателя = %v, ожидалось [400]", got)
	}
}
