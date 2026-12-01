// Упражнение 18.5 — HTTP-клиент с таймаутом
//
// Напиши клиент для API пользователей.
//
// New(baseURL, timeout) создаёт Client, у которого HTTP — СОБСТВЕННЫЙ
// *http.Client с заданным Timeout (никогда не используй http.DefaultClient
// в продакшене: у него нет таймаута).
//
// GetUser(ctx, id):
//   - GET {BaseURL}/users/{id} c заголовками "Accept: application/json" и
//     "User-Agent: gocourse-client/1.0";
//   - запрос создаётся через http.NewRequestWithContext — отмена ctx
//     прерывает запрос;
//   - 200 → декодировать JSON в User;
//   - 404 → ошибка, для которой errors.Is(err, ErrNotFound) == true;
//   - любой другой статус → *StatusError с кодом и первыми 512 байтами тела
//     (errors.As(err, &se) должен работать);
//   - некорректный JSON в ответе 200 → ошибка;
//   - тело ответа ВСЕГДА закрывается.
//
// CreateUser(ctx, u):
//   - POST {BaseURL}/users, тело — JSON пользователя,
//     "Content-Type: application/json", те же Accept и User-Agent;
//   - 201 → вернуть созданного пользователя из тела ответа;
//   - иной статус → *StatusError (как выше).
//
// Подсказка: defer resp.Body.Close() сразу после проверки err.
// Подсказка: io.LimitReader(resp.Body, 512) — прочитать не больше 512 байт.
// Подсказка: чтобы соединение вернулось в пул для повторного использования,
// тело нужно дочитать до конца (io.Copy(io.Discard, resp.Body)) перед Close.
package client

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// User — пользователь.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ErrNotFound — пользователь не найден.
var ErrNotFound = errors.New("client: не найдено")

// StatusError — неожиданный HTTP-статус.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string {
	// TODO: реализуй (например "client: статус 500: <тело>")
	return ""
}

// Client — клиент API пользователей.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New создаёт клиент с таймаутом.
func New(baseURL string, timeout time.Duration) *Client {
	// TODO: реализуй
	return &Client{}
}

// GetUser получает пользователя по id.
func (c *Client) GetUser(ctx context.Context, id int) (User, error) {
	// TODO: реализуй
	return User{}, nil
}

// CreateUser создаёт пользователя.
func (c *Client) CreateUser(ctx context.Context, u User) (User, error) {
	// TODO: реализуй
	return User{}, nil
}
