package findany

import (
	"runtime"
	"testing"
	"time"
)

type result struct {
	s  string
	ok bool
}

func call(t *testing.T, items []string, check func(string) bool, timeout time.Duration) result {
	t.Helper()
	ch := make(chan result, 1)
	go func() {
		s, ok := FindAny(items, check)
		ch <- result{s, ok}
	}()
	select {
	case r := <-ch:
		return r
	case <-time.After(timeout):
		t.Fatalf("FindAny не вернулась за %v", timeout)
		return result{}
	}
}

func TestFindAny(t *testing.T) {
	tests := []struct {
		name   string
		items  []string
		check  func(string) bool
		want   string
		wantOK bool
	}{
		{"один подходящий", []string{"a", "bb", "ccc"}, func(s string) bool { return len(s) == 2 }, "bb", true},
		{"нет подходящих", []string{"a", "b"}, func(s string) bool { return s == "z" }, "", false},
		{"пустой список", nil, func(string) bool { return true }, "", false},
		{"первый элемент", []string{"go"}, func(s string) bool { return s == "go" }, "go", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := call(t, tt.items, tt.check, 2*time.Second)
			if r.s != tt.want || r.ok != tt.wantOK {
				t.Errorf("FindAny(%q) = (%q, %v), ожидалось (%q, %v)", tt.items, r.s, r.ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestFindAnyManyMatches(t *testing.T) {
	items := []string{"x1", "x2", "x3", "y"}
	r := call(t, items, func(s string) bool { return s[0] == 'x' }, 2*time.Second)
	if !r.ok || r.s[0] != 'x' {
		t.Errorf("FindAny = (%q, %v), ожидался любой элемент на 'x' и true", r.s, r.ok)
	}
}

func TestFindAnyIsConcurrentAndFast(t *testing.T) {
	// 20 проверок по 100 мс: последовательно это 2 секунды, параллельно — ~0.1 с.
	items := make([]string, 20)
	for i := range items {
		items[i] = string(rune('a' + i))
	}
	slow := func(s string) bool {
		time.Sleep(100 * time.Millisecond)
		return false
	}
	start := time.Now()
	r := call(t, items, slow, 5*time.Second)
	if r.ok {
		t.Errorf("FindAny = (%q, true), ожидалось false", r.s)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("20 проверок по 100мс заняли %v — проверки должны идти одновременно", el)
	}
}

func TestFindAnyReturnsEarly(t *testing.T) {
	// "fast" подходит сразу, остальные думают 500 мс — ждать их не нужно.
	items := []string{"slow1", "fast", "slow2", "slow3"}
	check := func(s string) bool {
		if s == "fast" {
			return true
		}
		time.Sleep(500 * time.Millisecond)
		return false
	}
	start := time.Now()
	r := call(t, items, check, 3*time.Second)
	if r.s != "fast" || !r.ok {
		t.Fatalf("FindAny = (%q, %v), ожидалось (\"fast\", true)", r.s, r.ok)
	}
	if el := time.Since(start); el > 300*time.Millisecond {
		t.Errorf("FindAny вернулась через %v — после первого успеха не нужно ждать остальных", el)
	}
}

func TestFindAnyNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	items := make([]string, 50)
	for i := range items {
		items[i] = "v"
	}
	// Все подходят: первый ответ забран, остальные 49 горутин не должны зависнуть.
	r := call(t, items, func(string) bool { time.Sleep(10 * time.Millisecond); return true }, 2*time.Second)
	if !r.ok {
		t.Fatal("FindAny вернула false, хотя подходят все элементы")
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("через 2с после FindAny горутин %d, было %d — утечка: горутины зависли на отправке", n, before)
	}
}
