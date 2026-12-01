// Упражнение 13.4 — Банковский счёт-«актор» (решение)
package account

type opKind int

const (
	opDeposit opKind = iota
	opWithdraw
	opBalance
)

// request — сообщение горутине-владельцу. Ответ приходит в reply:
// для opBalance — баланс, для opWithdraw — 1 (успех) или 0 (отказ),
// для opDeposit — новый баланс (используется только как подтверждение).
type request struct {
	kind   opKind
	amount int
	reply  chan int
}

// Account — счёт, баланс которого принадлежит отдельной горутине.
type Account struct {
	requests chan request
}

// NewAccount создаёт счёт с начальным балансом и запускает горутину-владельца.
func NewAccount(initial int) *Account {
	a := &Account{requests: make(chan request)}
	go a.loop(initial)
	return a
}

// loop — единственное место, где живёт и меняется баланс. Переменная balance
// локальна для горутины, к ней физически нет доступа извне, поэтому гонок
// данных не бывает в принципе: запросы обрабатываются строго по одному.
func (a *Account) loop(balance int) {
	for req := range a.requests { // закрытие канала в Close завершает цикл
		switch req.kind {
		case opDeposit:
			balance += req.amount
			req.reply <- balance
		case opWithdraw:
			if req.amount <= balance {
				balance -= req.amount
				req.reply <- 1
			} else {
				req.reply <- 0
			}
		case opBalance:
			req.reply <- balance
		}
	}
}

// do отправляет запрос и ждёт ответа. Ответный канал буферизован на 1:
// владелец кладёт ответ и сразу идёт дальше, не дожидаясь, пока мы его заберём.
func (a *Account) do(kind opKind, amount int) int {
	reply := make(chan int, 1)
	a.requests <- request{kind: kind, amount: amount, reply: reply}
	return <-reply
}

// Deposit пополняет счёт на amount.
// Ждём ответа, чтобы операция была применена к моменту возврата.
func (a *Account) Deposit(amount int) { a.do(opDeposit, amount) }

// Withdraw снимает amount, если хватает денег, и сообщает об успехе.
// Проверка и списание происходят в одной горутине атомарно — между ними
// никто не может «влезть», в отличие от наивного if Balance() >= x { ... }.
func (a *Account) Withdraw(amount int) bool { return a.do(opWithdraw, amount) == 1 }

// Balance возвращает текущий баланс.
func (a *Account) Balance() int { return a.do(opBalance, 0) }

// Close останавливает горутину-владельца.
func (a *Account) Close() { close(a.requests) }
