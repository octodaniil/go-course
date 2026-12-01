package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// slowID — пользователь, на запрос которого сервер «зависает».
const slowID = 777

// fakeHandler — тестовая реализация API пользователей.
func fakeHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			http.Error(w, "нужен Accept: application/json", http.StatusNotAcceptable)
			return
		}
		if r.Header.Get("User-Agent") != "gocourse-client/1.0" {
			http.Error(w, "нужен User-Agent: gocourse-client/1.0", http.StatusForbidden)
			return
		}
		switch r.PathValue("id") {
		case "1":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":1,"name":"Аня","email":"anya@example.com"}`)
		case "2":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":2,"name":`) // битый JSON
		case "500":
			http.Error(w, strings.Repeat("ошибка базы ", 200), http.StatusInternalServerError)
		case "777": // slowID
			select { // ждём, пока клиент не сдастся (или 5 с)
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		default:
			http.Error(w, "нет такого", http.StatusNotFound)
		}
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Accept") != "application/json" ||
			r.Header.Get("User-Agent") != "gocourse-client/1.0" {
			http.Error(w, "не те заголовки", http.StatusBadRequest)
			return
		}
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "плохой JSON", http.StatusBadRequest)
			return
		}
		if u.Name == "" {
			http.Error(w, "name обязателен", http.StatusUnprocessableEntity)
			return
		}
		u.ID = 42
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(u)
	})
	return mux
}

// fakeAPI запускает тестовый сервер API пользователей.
func fakeAPI(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(fakeHandler())
	t.Cleanup(srv.Close)
	return srv
}

func TestNew(t *testing.T) {
	c := New("http://example.invalid", 3*time.Second)
	if c == nil || c.HTTP == nil {
		t.Fatal("New должен вернуть клиент с собственным *http.Client")
	}
	if c.HTTP == http.DefaultClient {
		t.Error("нельзя использовать http.DefaultClient")
	}
	if c.HTTP.Timeout != 3*time.Second {
		t.Errorf("Timeout = %v, ожидалось 3s", c.HTTP.Timeout)
	}
	if c.BaseURL != "http://example.invalid" {
		t.Errorf("BaseURL = %q", c.BaseURL)
	}
}

func TestGetUser(t *testing.T) {
	srv := fakeAPI(t)
	c := New(srv.URL, 2*time.Second)

	u, err := c.GetUser(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetUser(1): неожиданная ошибка: %v", err)
	}
	if want := (User{1, "Аня", "anya@example.com"}); u != want {
		t.Errorf("GetUser(1) = %+v, ожидалось %+v", u, want)
	}
}

func TestGetUserErrors(t *testing.T) {
	srv := fakeAPI(t)
	c := New(srv.URL, 2*time.Second)

	_, err := c.GetUser(context.Background(), 404)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetUser(404): ошибка %v, ожидалась ErrNotFound", err)
	}

	_, err = c.GetUser(context.Background(), 2)
	if err == nil {
		t.Error("GetUser(битый JSON) должен вернуть ошибку")
	}

	_, err = c.GetUser(context.Background(), 500)
	var se *StatusError
	if !errors.As(err, &se) {
		t.Fatalf("GetUser(500): ошибка %v (%T), ожидался *StatusError", err, err)
	}
	if se.Code != 500 {
		t.Errorf("StatusError.Code = %d, ожидалось 500", se.Code)
	}
	if len(se.Body) == 0 || len(se.Body) > 512 {
		t.Errorf("StatusError.Body должен содержать от 1 до 512 байт тела, длина %d", len(se.Body))
	}
	if !strings.Contains(se.Error(), "500") {
		t.Errorf("StatusError.Error() = %q, должно содержать код статуса", se.Error())
	}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// Сервер «висит» — клиент должен сдаться по своему Timeout.
func TestClientTimeout(t *testing.T) {
	srv := fakeAPI(t)
	c := New(srv.URL, 100*time.Millisecond)

	start := time.Now()
	done := make(chan error, 1)
	go func() {
		_, err := c.GetUser(context.Background(), slowID)
		done <- err
	}()
	select {
	case err := <-done:
		if !isTimeout(err) {
			t.Errorf("ожидалась ошибка таймаута (net.Error с Timeout() == true), получено %v", err)
		}
		if el := time.Since(start); el > 2*time.Second {
			t.Errorf("таймаут 100ms сработал только через %v", el)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("клиент завис: Timeout не установлен")
	}
}

// Отмена через контекст.
func TestContextDeadline(t *testing.T) {
	srv := fakeAPI(t)
	c := New(srv.URL, 10*time.Second) // таймаут клиента большой — сработать должен ctx

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := c.GetUser(ctx, slowID)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("ошибка %v, ожидалась context.DeadlineExceeded (используй NewRequestWithContext)", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("запрос не прервался по дедлайну контекста")
	}
}

func TestCreateUser(t *testing.T) {
	srv := fakeAPI(t)
	c := New(srv.URL, 2*time.Second)

	got, err := c.CreateUser(context.Background(), User{Name: "Пётр", Email: "petr@example.com"})
	if err != nil {
		t.Fatalf("CreateUser: неожиданная ошибка: %v", err)
	}
	if want := (User{42, "Пётр", "petr@example.com"}); got != want {
		t.Errorf("CreateUser = %+v, ожидалось %+v", got, want)
	}

	_, err = c.CreateUser(context.Background(), User{Email: "nobody@example.com"})
	var se *StatusError
	if !errors.As(err, &se) || se.Code != http.StatusUnprocessableEntity {
		t.Errorf("CreateUser без имени: ошибка %v, ожидался *StatusError с кодом 422", err)
	}
}

// Тело ответа должно закрываться, а соединения — переиспользоваться.
func TestConnectionReuse(t *testing.T) {
	var mu sync.Mutex
	newConns := 0
	// ConnState нужно задать ДО запуска сервера — поэтому NewUnstartedServer.
	srv := httptest.NewUnstartedServer(fakeHandler())
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			mu.Lock()
			newConns++
			mu.Unlock()
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)
	c := New(srv.URL, 2*time.Second)
	for i := 0; i < 10; i++ {
		c.GetUser(context.Background(), 1)
		c.GetUser(context.Background(), 404)
		c.GetUser(context.Background(), 500)
	}
	mu.Lock()
	defer mu.Unlock()
	if newConns == 0 {
		t.Fatal("клиент не сделал ни одного запроса")
	}
	if newConns > 2 {
		t.Errorf("на 30 последовательных запросов открыто %d соединений — тело ответа не закрывается/не дочитывается", newConns)
	}
}
