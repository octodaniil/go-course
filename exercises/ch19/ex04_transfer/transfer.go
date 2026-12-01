// Упражнение 19.4 — Транзакционный перевод денег
//
// В database/sql транзакция выглядит так:
//
//	tx, _ := db.BeginTx(ctx, nil)
//	defer tx.Rollback()          // no-op, если уже был Commit
//	... tx.ExecContext(...) ...
//	return tx.Commit()
//
// Здесь мы построим такую же модель для in-memory хранилища счетов.
//
// Часть 1. Store.WithTx(fn):
//   - на время транзакции хранилище блокируется (транзакции выполняются
//     последовательно — уровень изоляции SERIALIZABLE «для бедных»);
//   - fn получает *Tx; tx.Get/tx.Set читают и пишут в РАБОЧУЮ КОПИЮ
//     изменений, не трогая основное хранилище;
//   - если fn вернула nil — изменения применяются (commit);
//     если ошибку — отбрасываются (rollback), а ошибка возвращается как есть;
//   - Get/Set несуществующего счёта возвращают ErrAccountNotFound
//     (создавать счета через Set нельзя).
//
// Часть 2. Transfer(s, from, to, amount) — перевод через WithTx:
//   - amount <= 0 — ErrInvalidAmount; from == to — ErrSameAccount;
//   - сначала СПИСЫВАЕМ с from (если денег не хватает — ErrInsufficientFunds),
//     потом ЗАЧИСЛЯЕМ на to; если to не существует, списание должно
//     откатиться — в этом весь смысл транзакции.
//
// Store.Balance(id) возвращает текущий (зафиксированный) баланс или
// ErrAccountNotFound.
//
// Подсказка: Tx может хранить ссылку на «закоммиченную» map и свою map
// изменений (writes). Get сначала смотрит в writes, потом в основную map.
// Commit — просто перенос writes в основную map.
package transfer

import (
	"errors"
	"sync"
)

// Ошибки домена.
var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrSameAccount       = errors.New("cannot transfer to the same account")
)

// Store — хранилище балансов.
type Store struct {
	mu       sync.Mutex
	balances map[string]int64
}

// NewStore создаёт хранилище с начальными балансами (map копируется).
func NewStore(initial map[string]int64) *Store {
	b := make(map[string]int64, len(initial))
	for k, v := range initial {
		b[k] = v
	}
	return &Store{balances: b}
}

// Balance возвращает зафиксированный баланс счёта.
func (s *Store) Balance(id string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.balances[id]
	if !ok {
		return 0, ErrAccountNotFound
	}
	return v, nil
}

// Tx — транзакция над Store.
type Tx struct {
	// TODO: добавь поля
}

// Get возвращает баланс с учётом изменений, сделанных в этой транзакции.
func (tx *Tx) Get(id string) (int64, error) {
	// TODO: реализуй
	return 0, nil
}

// Set записывает новый баланс в рамках транзакции.
func (tx *Tx) Set(id string, v int64) error {
	// TODO: реализуй
	return nil
}

// WithTx выполняет fn в транзакции: commit при nil, rollback при ошибке.
func (s *Store) WithTx(fn func(tx *Tx) error) error {
	// TODO: реализуй
	return nil
}

// Transfer переводит amount со счёта from на счёт to атомарно.
func Transfer(s *Store, from, to string, amount int64) error {
	// TODO: реализуй
	return nil
}
