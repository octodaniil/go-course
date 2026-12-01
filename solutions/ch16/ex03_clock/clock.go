// Упражнение 16.3 — Тестируемое время: внедрение часов (решение)
package clock

import (
	"sync"
	"time"
)

// Clock — источник текущего времени.
//
// Интерфейс крошечный — один метод. Маленькие интерфейсы легко подменять
// в тестах и легко реализовывать; объявлять их принято на стороне
// потребителя (здесь — рядом с Sessions), а не рядом с реализацией.
type Clock interface {
	Now() time.Time
}

// RealClock — настоящие часы.
type RealClock struct{}

// Now возвращает текущее время.
func (RealClock) Now() time.Time { return time.Now() }

// Sessions — хранилище сессий с ограниченным временем жизни.
type Sessions struct {
	clock Clock
	ttl   time.Duration

	mu       sync.Mutex
	lastSeen map[string]time.Time // id → момент последнего Start/Touch
}

// NewSessions создаёт хранилище с часами clock и временем жизни ttl.
func NewSessions(clock Clock, ttl time.Duration) *Sessions {
	return &Sessions{clock: clock, ttl: ttl, lastSeen: make(map[string]time.Time)}
}

// Start начинает или перезапускает сессию.
func (s *Sessions) Start(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastSeen[id] = s.clock.Now()
}

// Active сообщает, активна ли сессия.
func (s *Sessions) Active(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeLocked(id, s.clock.Now())
}

// Touch продлевает активную сессию.
func (s *Sessions) Touch(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	if !s.activeLocked(id, now) {
		return false
	}
	s.lastSeen[id] = now
	return true
}

// Cleanup удаляет истёкшие сессии и возвращает их количество.
func (s *Sessions) Cleanup() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now() // одно «сейчас» на весь проход — результат согласован
	removed := 0
	for id := range s.lastSeen {
		if !s.activeLocked(id, now) {
			delete(s.lastSeen, id) // удалять во время range по map можно
			removed++
		}
	}
	return removed
}

// activeLocked — общая проверка; вызывать под s.mu.
// Суффикс Locked — распространённое соглашение: «вызывающий уже держит мьютекс».
func (s *Sessions) activeLocked(id string, now time.Time) bool {
	t, ok := s.lastSeen[id]
	return ok && now.Sub(t) < s.ttl // строго меньше: ровно через ttl — истекла
}
