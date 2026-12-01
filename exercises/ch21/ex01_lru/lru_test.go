package lru

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"
)

// fakeClock — управляемые «часы» для тестов TTL: время двигается только
// когда тест вызывает Advance. Никаких time.Sleep и флаки-тестов.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func mustGet[K comparable, V comparable](t *testing.T, c *Cache[K, V], k K, want V) {
	t.Helper()
	got, ok := c.Get(k)
	if !ok || got != want {
		t.Errorf("Get(%v) = %v, %v; ожидалось %v, true", k, got, ok, want)
	}
}

func mustMiss[K comparable, V any](t *testing.T, c *Cache[K, V], k K) {
	t.Helper()
	if got, ok := c.Get(k); ok {
		t.Errorf("Get(%v) = %v, true; ожидалось отсутствие ключа", k, got)
	}
}

// Этап 1: базовый LRU.

func TestBasicGetSet(t *testing.T) {
	c := New[string, int](3, 0)
	if c == nil {
		t.Fatal("New вернула nil")
	}
	mustMiss(t, c, "a")
	c.Set("a", 1)
	c.Set("b", 2)
	mustGet(t, c, "a", 1)
	mustGet(t, c, "b", 2)
	c.Set("a", 10) // обновление значения
	mustGet(t, c, "a", 10)
	if c.Len() != 2 {
		t.Errorf("Len() = %d, ожидалось 2", c.Len())
	}
}

func TestEvictionOrder(t *testing.T) {
	c := New[string, int](3, 0)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	// Обращение к "a" делает его самым свежим; вытеснен должен быть "b".
	mustGet(t, c, "a", 1)
	c.Set("d", 4)
	mustMiss(t, c, "b")
	if got, want := c.Keys(), []string{"d", "a", "c"}; !slices.Equal(got, want) {
		t.Errorf("Keys() = %v, ожидалось %v (от самого свежего к самому старому)", got, want)
	}
	// Перезапись существующего ключа тоже делает его свежим.
	c.Set("c", 30)
	c.Set("e", 5)
	if got, want := c.Keys(), []string{"e", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("Keys() = %v, ожидалось %v", got, want)
	}
}

func TestDelete(t *testing.T) {
	c := New[int, string](2, 0)
	c.Set(1, "one")
	if !c.Delete(1) {
		t.Error("Delete(1) существующего ключа должен вернуть true")
	}
	if c.Delete(1) {
		t.Error("повторный Delete(1) должен вернуть false")
	}
	mustMiss(t, c, 1)
	if c.Len() != 0 {
		t.Errorf("Len() после удаления = %d, ожидалось 0", c.Len())
	}
}

func TestUnlimitedCapacity(t *testing.T) {
	c := New[int, int](0, 0)
	for i := range 1000 {
		c.Set(i, i*i)
	}
	if c.Len() != 1000 {
		t.Errorf("при capacity <= 0 кэш не ограничен: Len() = %d, ожидалось 1000", c.Len())
	}
	mustGet(t, c, 0, 0)
	mustGet(t, c, 999, 999*999)
}

func TestGenericStructValue(t *testing.T) {
	type user struct {
		Name string
		Age  int
	}
	c := New[int, user](2, 0)
	c.Set(1, user{"Аня", 30})
	mustGet(t, c, 1, user{"Аня", 30})
}

// Этап 2: TTL.

func TestTTL(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](10, time.Minute, WithClock(clock.Now))
	c.Set("a", 1)
	clock.Advance(30 * time.Second)
	c.Set("b", 2)
	mustGet(t, c, "a", 1)

	clock.Advance(31 * time.Second) // "a" прожил 61с, "b" — 31с
	mustMiss(t, c, "a")
	mustGet(t, c, "b", 2)
	if c.Len() != 1 {
		t.Errorf("Len() должен считать только живые записи: %d, ожидалось 1", c.Len())
	}

	// Set существующего ключа продлевает TTL.
	c.Set("b", 20)
	clock.Advance(45 * time.Second) // с момента обновления прошло 45с < 1м
	mustGet(t, c, "b", 20)

	clock.Advance(time.Hour)
	if got := c.Keys(); len(got) != 0 {
		t.Errorf("Keys() после истечения всех TTL = %v, ожидался пустой список", got)
	}
}

func TestGetDoesNotExtendTTL(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](10, time.Minute, WithClock(clock.Now))
	c.Set("a", 1)
	clock.Advance(50 * time.Second)
	mustGet(t, c, "a", 1)
	clock.Advance(20 * time.Second)
	mustMiss(t, c, "a")
}

func TestPurgeExpired(t *testing.T) {
	clock := newFakeClock()
	c := New[int, int](0, time.Second, WithClock(clock.Now))
	for i := range 5 {
		c.Set(i, i)
	}
	clock.Advance(2 * time.Second)
	c.Set(100, 100)
	if n := c.PurgeExpired(); n != 5 {
		t.Errorf("PurgeExpired() = %d, ожидалось 5", n)
	}
	if c.Len() != 1 {
		t.Errorf("после PurgeExpired Len() = %d, ожидалось 1", c.Len())
	}
}

// Этап 3: статистика.

func TestStats(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](2, time.Minute, WithClock(clock.Now))
	c.Set("a", 1)
	c.Set("b", 2)
	c.Get("a")    // hit
	c.Get("zzz")  // miss
	c.Set("c", 3) // вытесняет "b" — eviction
	c.Get("b")    // miss
	clock.Advance(2 * time.Minute)
	c.Get("a") // истёк — miss, но это НЕ eviction
	want := Stats{Hits: 1, Misses: 3, Evictions: 1}
	if got := c.Stats(); got != want {
		t.Errorf("Stats() = %+v, ожидалось %+v", got, want)
	}
}

// Этап 4: потокобезопасность (запускай с -race).

func TestConcurrentAccess(t *testing.T) {
	c := New[int, string](50, time.Hour)
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 2000 {
					k := (g*31 + i) % 100
					switch i % 4 {
					case 0:
						c.Set(k, fmt.Sprint(k))
					case 1:
						if v, ok := c.Get(k); ok && v != fmt.Sprint(k) {
							t.Errorf("Get(%d) = %q — данные перепутаны", k, v)
						}
					case 2:
						c.Delete(k)
					default:
						_ = c.Len()
						_ = c.Keys()
					}
				}
			}()
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("конкурентный тест не завершился за 10с — дедлок?")
	}
	if n := c.Len(); n > 50 {
		t.Errorf("Len() = %d превышает capacity 50", n)
	}
	s := c.Stats()
	if s.Hits+s.Misses == 0 {
		t.Errorf("Stats() не посчитала ни одного Get: %+v", s)
	}
}
