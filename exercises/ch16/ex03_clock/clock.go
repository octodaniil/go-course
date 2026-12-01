// Упражнение 16.3 — Тестируемое время: внедрение часов
//
// Код, который напрямую зовёт time.Now(), тяжело тестировать: чтобы
// проверить «сессия истекает через 30 минут», тесту пришлось бы спать
// 30 минут. Решение — зависимость от интерфейса Clock: в бою передаём
// настоящие часы, в тесте — фальшивые, которые можно двигать вручную.
//
// Реализуй RealClock — реализацию Clock поверх time.Now(), и хранилище
// сессий Sessions с временем жизни ttl:
//   - NewSessions(clock, ttl) — конструктор;
//   - Start(id) — начать (или перезапустить) сессию в момент clock.Now();
//   - Active(id) — true, если сессия существует и с момента последнего
//     Start/Touch прошло СТРОГО меньше ttl (ровно через ttl сессия уже
//     истекла);
//   - Touch(id) — если сессия активна, продлить её (отсчёт ttl заново от
//     текущего момента) и вернуть true; иначе вернуть false и ничего не
//     менять (истёкшую сессию Touch не воскрешает);
//   - Cleanup() — удалить все истёкшие сессии и вернуть, сколько удалено.
//
// Все методы Sessions должны быть безопасны для конкурентного вызова.
// НИГДЕ в Sessions нельзя звать time.Now() напрямую — только s.clock.Now().
//
// Тест подсовывает фальшивые часы (fakeClock в clock_test.go) — посмотри,
// как они устроены: это и есть тестовый дубль «fake».
package clock

import "time"

// Clock — источник текущего времени.
type Clock interface {
	Now() time.Time
}

// RealClock — настоящие часы.
type RealClock struct{}

// Now возвращает текущее время.
func (RealClock) Now() time.Time {
	// TODO: реализуй
	return time.Time{}
}

// Sessions — хранилище сессий с ограниченным временем жизни.
type Sessions struct {
	// TODO: добавь поля
}

// NewSessions создаёт хранилище с часами clock и временем жизни ttl.
func NewSessions(clock Clock, ttl time.Duration) *Sessions {
	// TODO: реализуй
	return &Sessions{}
}

// Start начинает или перезапускает сессию.
func (s *Sessions) Start(id string) {
	// TODO: реализуй
}

// Active сообщает, активна ли сессия.
func (s *Sessions) Active(id string) bool {
	// TODO: реализуй
	return false
}

// Touch продлевает активную сессию.
func (s *Sessions) Touch(id string) bool {
	// TODO: реализуй
	return false
}

// Cleanup удаляет истёкшие сессии и возвращает их количество.
func (s *Sessions) Cleanup() int {
	// TODO: реализуй
	return 0
}
