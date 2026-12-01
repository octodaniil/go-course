// Упражнение 8.2 — Банковский счёт
//
// Реализуй тип Account — банковский счёт. Суммы хранятся в КОПЕЙКАХ (int64): деньги
// никогда не хранят во float64 из-за ошибок округления (0.1 + 0.2 != 0.3).
//
// Поля структуры придумай сам и сделай их НЕэкспортируемыми (с маленькой буквы), чтобы
// внешний код не мог «нарисовать» себе баланс: account.balance = 1_000_000 не должно
// компилироваться в другом пакете. Доступ к данным — только через методы.
//
// Требования:
//   - NewAccount(owner) — конструктор. Пустое имя владельца (или из одних пробелов) —
//     ошибка ErrEmptyOwner. Новый счёт имеет нулевой баланс.
//   - Owner() — имя владельца; Balance() — текущий баланс.
//   - Deposit(amount) — пополнение. amount <= 0 — ошибка ErrInvalidAmount.
//   - Withdraw(amount) — снятие. amount <= 0 — ErrInvalidAmount; если денег не хватает —
//     ErrInsufficientFunds, баланс при этом не меняется.
//   - History() — список всех УСПЕШНЫХ операций: пополнение — положительное число,
//     снятие — отрицательное. Возвращай КОПИЮ: изменение полученного среза не должно
//     менять историю внутри счёта.
//   - Transfer(from, to, amount) — функция (не метод!) перевода между счетами. Ошибки — как
//     у Withdraw/Deposit; при ошибке ни один счёт не меняется. Перевод самому себе —
//     ошибка ErrSameAccount.
//
// Подсказка: у методов, меняющих счёт, получатель — указатель (*Account). Для
// единообразия сделай указателем получатель всех методов.
// Подсказка: slices.Clone(s) делает копию среза.
package account

import "errors"

// Ошибки, которые возвращают методы счёта. Их можно сравнивать через == (или errors.Is).
var (
	ErrEmptyOwner        = errors.New("account: пустое имя владельца")
	ErrInvalidAmount     = errors.New("account: сумма должна быть положительной")
	ErrInsufficientFunds = errors.New("account: недостаточно средств")
	ErrSameAccount       = errors.New("account: перевод на тот же счёт")
)

// Account — банковский счёт.
type Account struct {
	// TODO: добавь поля
}

// NewAccount создаёт счёт для owner.
func NewAccount(owner string) (*Account, error) {
	// TODO: реализуй
	return &Account{}, nil
}

// Owner возвращает имя владельца.
func (a *Account) Owner() string {
	// TODO: реализуй
	return ""
}

// Balance возвращает баланс в копейках.
func (a *Account) Balance() int64 {
	// TODO: реализуй
	return 0
}

// Deposit пополняет счёт на amount копеек.
func (a *Account) Deposit(amount int64) error {
	// TODO: реализуй
	return nil
}

// Withdraw снимает со счёта amount копеек.
func (a *Account) Withdraw(amount int64) error {
	// TODO: реализуй
	return nil
}

// History возвращает копию истории успешных операций.
func (a *Account) History() []int64 {
	// TODO: реализуй
	return nil
}

// Transfer переводит amount копеек со счёта from на счёт to.
func Transfer(from, to *Account, amount int64) error {
	// TODO: реализуй
	return nil
}
