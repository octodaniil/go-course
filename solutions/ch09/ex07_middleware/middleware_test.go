package middleware

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func hello() Handler {
	return HandlerFunc(func(req Request) (string, error) {
		return "hello, " + req.User, nil
	})
}

// serve вызывает обработчик и превращает необработанную панику в провал теста,
// чтобы один неудачный тест не ронял все остальные.
func serve(t *testing.T, h Handler, req Request) (resp string, err error) {
	t.Helper()
	if h == nil {
		t.Fatal("обработчик равен nil")
	}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("паника не была перехвачена: %v", r)
		}
	}()
	return h.Serve(req)
}

func TestHandlerFunc(t *testing.T) {
	resp, err := serve(t, hello(), Request{User: "ann"})
	if resp != "hello, ann" || err != nil {
		t.Errorf("HandlerFunc.Serve = (%q, %v), ожидалось (%q, nil)", resp, err, "hello, ann")
	}
}

func TestChainOrder(t *testing.T) {
	var trace []string
	mark := func(name string) Middleware {
		return func(next Handler) Handler {
			return HandlerFunc(func(req Request) (string, error) {
				trace = append(trace, name+" in")
				resp, err := next.Serve(req)
				trace = append(trace, name+" out")
				return resp, err
			})
		}
	}
	h := Chain(hello(), mark("a"), mark("b"), mark("c"))
	resp, err := serve(t, h, Request{User: "bob"})
	if resp != "hello, bob" || err != nil {
		t.Errorf("ответ = (%q, %v), ожидалось (%q, nil)", resp, err, "hello, bob")
	}
	want := []string{"a in", "b in", "c in", "c out", "b out", "a out"}
	if !reflect.DeepEqual(trace, want) {
		t.Errorf("порядок вызовов = %v, ожидалось %v", trace, want)
	}

	// Без middleware Chain возвращает исходный обработчик.
	resp, _ = serve(t, Chain(hello()), Request{User: "x"})
	if resp != "hello, x" {
		t.Errorf("Chain без middleware: ответ %q, ожидалось %q", resp, "hello, x")
	}
}

func TestLogging(t *testing.T) {
	var log []string
	h := Chain(hello(), Logging(&log), RequireUser)

	serve(t, h, Request{User: "ann", Path: "/a"})
	_, err := serve(t, h, Request{Path: "/b"})
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("ошибка = %v, ожидалось ErrUnauthorized", err)
	}
	want := []string{"-> /a", "<- /a", "-> /b", "<- /b error: unauthorized"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("лог = %q, ожидалось %q", log, want)
	}
}

func TestRequireUser(t *testing.T) {
	called := false
	inner := HandlerFunc(func(req Request) (string, error) {
		called = true
		return "ok", nil
	})
	_, err := serve(t, RequireUser(inner), Request{})
	if !errors.Is(err, ErrUnauthorized) || called {
		t.Errorf("без пользователя: err=%v, внутренний вызван=%v; ожидалось ErrUnauthorized и false", err, called)
	}
	resp, err := serve(t, RequireUser(inner), Request{User: "u"})
	if resp != "ok" || err != nil || !called {
		t.Errorf("с пользователем: (%q, %v), вызван=%v; ожидалось (\"ok\", nil), true", resp, err, called)
	}
}

func TestRecover(t *testing.T) {
	boom := HandlerFunc(func(req Request) (string, error) {
		panic("всё сломалось")
	})
	var log []string
	h := Chain(boom, Logging(&log), Recover)
	resp, err := serve(t, h, Request{Path: "/panic"})
	if err == nil || err.Error() != "panic: всё сломалось" {
		t.Errorf("ошибка = %v, ожидалось %q", err, "panic: всё сломалось")
	}
	if resp != "" {
		t.Errorf("ответ при панике = %q, ожидалось пустой", resp)
	}
	if len(log) != 2 || !strings.HasPrefix(log[1], "<- /panic error: panic:") {
		t.Errorf("лог = %q: Logging снаружи Recover должен увидеть ошибку", log)
	}

	// Без паники Recover прозрачен.
	resp, err = serve(t, Recover(hello()), Request{User: "z"})
	if resp != "hello, z" || err != nil {
		t.Errorf("Recover без паники = (%q, %v)", resp, err)
	}
}

func TestPrefix(t *testing.T) {
	h := Chain(hello(), Prefix("["), Prefix(">"))
	resp, _ := serve(t, h, Request{User: "q"})
	if want := "[>hello, q"; resp != want {
		t.Errorf("ответ = %q, ожидалось %q", resp, want)
	}
	h = Chain(hello(), Prefix("!"), RequireUser)
	resp, err := serve(t, h, Request{})
	if resp != "" || !errors.Is(err, ErrUnauthorized) {
		t.Errorf("Prefix при ошибке = (%q, %v), ожидалось (\"\", ErrUnauthorized)", resp, err)
	}
}
