// Упражнение 19.4 — Транзакционный перевод денег (решение)
package transfer

import (
	"errors"
	"fmt"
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
//
// committed — основная map (читаем, но не пишем до commit);
// writes — «буфер» изменений транзакции. Откат — это просто
// выбросить writes. Так устроен и redo-буфер во многих СУБД.
type Tx struct {
	committed map[string]int64
	writes    map[string]int64
}

// Get возвращает баланс с учётом изменений, сделанных в этой транзакции.
func (tx *Tx) Get(id string) (int64, error) {
	if v, ok := tx.writes[id]; ok {
		return v, nil
	}
	v, ok := tx.committed[id]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrAccountNotFound, id)
	}
	return v, nil
}

// Set записывает новый баланс в рамках транзакции.
func (tx *Tx) Set(id string, v int64) error {
	if _, ok := tx.committed[id]; !ok {
		return fmt.Errorf("%w: %q", ErrAccountNotFound, id)
	}
	tx.writes[id] = v
	return nil
}

// WithTx выполняет fn в транзакции: commit при nil, rollback при ошибке.
//
// Мьютекс держится всю транзакцию — это гарантирует, что между чтением
// баланса и записью никто не вклинится (иначе два перевода могли бы
// оба увидеть «100» и оба списать — классический lost update).
func (s *Store) WithTx(fn func(tx *Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := &Tx{committed: s.balances, writes: make(map[string]int64)}
	if err := fn(tx); err != nil {
		return err // rollback: writes просто выбрасываются
	}
	for id, v := range tx.writes { // commit
		s.balances[id] = v
	}
	return nil
}

// Transfer переводит amount со счёта from на счёт to атомарно.
func Transfer(s *Store, from, to string, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if from == to {
		return ErrSameAccount
	}
	return s.WithTx(func(tx *Tx) error {
		fromBal, err := tx.Get(from)
		if err != nil {
			return err
		}
		if fromBal < amount {
			return fmt.Errorf("%w: на счёте %q %d, нужно %d", ErrInsufficientFunds, from, fromBal, amount)
		}
		if err := tx.Set(from, fromBal-amount); err != nil {
			return err
		}
		toBal, err := tx.Get(to)
		if err != nil {
			return err // списание выше будет откатано
		}
		return tx.Set(to, toBal+amount)
	})
}
