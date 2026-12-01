package middleware

import (
	"slices"
	"strings"
	"testing"
)

func echo(req string) string { return "echo:" + req }

func TestChainEmpty(t *testing.T) {
	h := Chain(echo)
	if got := h("x"); got != "echo:x" {
		t.Errorf("Chain(echo)(\"x\") = %q, ожидалось \"echo:x\"", got)
	}
}

func TestPrefixOrder(t *testing.T) {
	h := Chain(echo, Prefix("[a]"), Prefix("[b]"))
	if got, want := h("x"), "[a][b]echo:x"; got != want {
		t.Errorf("Chain(echo, Prefix(a), Prefix(b))(\"x\") = %q, ожидалось %q (первый middleware — внешний)", got, want)
	}
}

func TestLogging(t *testing.T) {
	var log []string
	h := Chain(echo, Logging(&log), Prefix("!"))
	got := h("ping")
	if got != "!echo:ping" {
		t.Errorf("ответ = %q, ожидалось \"!echo:ping\"", got)
	}
	want := []string{"-> ping", "<- !echo:ping"}
	if !slices.Equal(log, want) {
		t.Errorf("журнал = %q, ожидалось %q", log, want)
	}

	// Logging внутри цепочки видит запрос и ответ ВНУТРЕННЕГО обработчика.
	log = nil
	h2 := Chain(echo, Prefix("!"), Logging(&log))
	h2("pong")
	want2 := []string{"-> pong", "<- echo:pong"}
	if !slices.Equal(log, want2) {
		t.Errorf("журнал = %q, ожидалось %q", log, want2)
	}
}

func TestRecover(t *testing.T) {
	boom := func(req string) string {
		if req == "bad" {
			panic("плохой запрос")
		}
		return "ok:" + req
	}
	h := Chain(boom, Recover("ошибка"))
	if got := h("good"); got != "ok:good" {
		t.Errorf("h(\"good\") = %q, ожидалось \"ok:good\"", got)
	}
	if got, want := h("bad"), "ошибка: плохой запрос"; got != want {
		t.Errorf("h(\"bad\") = %q, ожидалось %q", got, want)
	}
}

func TestRecoverWithLogging(t *testing.T) {
	var log []string
	boom := func(string) string { panic("бум") }
	// Recover снаружи Logging: паника пролетает сквозь Logging (запись
	// "<-" не появится), но Recover её поймает.
	h := Chain(boom, Recover("сбой"), Logging(&log))
	if got := h("q"); got != "сбой: бум" {
		t.Errorf("h(\"q\") = %q, ожидалось \"сбой: бум\"", got)
	}
	if want := []string{"-> q"}; !slices.Equal(log, want) {
		t.Errorf("журнал = %q, ожидалось %q", log, want)
	}
}

func TestCache(t *testing.T) {
	calls := 0
	slow := func(req string) string {
		calls++
		return strings.ToUpper(req)
	}
	h := Chain(slow, Cache())
	for _, req := range []string{"a", "b", "a", "a", "b", "c"} {
		if got := h(req); got != strings.ToUpper(req) {
			t.Errorf("h(%q) = %q, ожидалось %q", req, got, strings.ToUpper(req))
		}
	}
	if calls != 3 {
		t.Errorf("обработчик вызван %d раз, ожидалось 3", calls)
	}

	// Каждый вызов Cache() — свой кэш.
	calls = 0
	h2 := Chain(slow, Cache())
	h2("a")
	if calls != 1 {
		t.Errorf("новый Cache() использовал чужой кэш (calls = %d, ожидалось 1)", calls)
	}
}

func TestCount(t *testing.T) {
	n := 0
	h := Chain(echo, Count(&n), Prefix(">"))
	for range 5 {
		h("x")
	}
	if n != 5 {
		t.Errorf("Count насчитал %d, ожидалось 5", n)
	}
}
