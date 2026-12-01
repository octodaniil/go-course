// Упражнение 8.2 — Банковский счёт (решение)
package account

import (
	"errors"
	"slices"
	"strings"
)

// Ошибки, которые возвращают методы счёта. Их можно сравнивать через == (или errors.Is).
var (
	ErrEmptyOwner        = errors.New("account: пустое имя владельца")
	ErrInvalidAmount     = errors.New("account: сумма должна быть положительной")
	ErrInsufficientFunds = errors.New("account: недостаточно средств")
	ErrSameAccount       = errors.New("account: перевод на тот же счёт")
)

// Account — банковский счёт.
// Все поля неэкспортируемые: менять баланс можно только через методы,
// которые проверяют инварианты (баланс не уходит в минус, суммы положительны).
type Account struct {
	owner   string
	balance int64   // в копейках
	history []int64 // успешные операции: + пополнение, − снятие
}

// NewAccount создаёт счёт для owner.
func NewAccount(owner string) (*Account, error) {
	if strings.TrimSpace(owner) == "" {
		return nil, ErrEmptyOwner
	}
	return &Account{owner: owner}, nil
}

// Owner возвращает имя владельца.
func (a *Account) Owner() string { return a.owner }

// Balance возвращает баланс в копейках.
func (a *Account) Balance() int64 { return a.balance }

// Deposit пополняет счёт на amount копеек.
func (a *Account) Deposit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.balance += amount
	a.history = append(a.history, amount)
	return nil
}

// Withdraw снимает со счёта amount копеек.
func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > a.balance {
		return ErrInsufficientFunds // проверяем ДО изменения состояния
	}
	a.balance -= amount
	a.history = append(a.history, -amount)
	return nil
}

// History возвращает копию истории успешных операций.
// Если вернуть сам a.history, вызывающий код получил бы заголовок среза,
// указывающий на внутренний массив, и мог бы «переписать» историю.
func (a *Account) History() []int64 {
	return slices.Clone(a.history)
}

// Transfer переводит amount копеек со счёта from на счёт to.
// Это функция, а не метод: операция симметрично касается двух счетов.
func Transfer(from, to *Account, amount int64) error {
	if from == to {
		return ErrSameAccount // сравниваем указатели: это один и тот же объект
	}
	// Сначала снимаем: Withdraw проверит сумму и баланс и при ошибке ничего не изменит.
	if err := from.Withdraw(amount); err != nil {
		return err
	}
	// Deposit не может завершиться ошибкой: amount уже проверен как положительный.
	return to.Deposit(amount)
}
