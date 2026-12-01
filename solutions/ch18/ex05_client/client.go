// Упражнение 18.5 — HTTP-клиент с таймаутом (решение)
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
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
	return fmt.Sprintf("client: статус %d: %s", e.Code, e.Body)
}

// Client — клиент API пользователей.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

const userAgent = "gocourse-client/1.0"

// New создаёт клиент с таймаутом.
//
// Timeout у http.Client ограничивает ВЕСЬ запрос: соединение, отправку,
// ожидание заголовков и чтение тела. У http.DefaultClient таймаута нет —
// зависший сервер подвесит горутину навсегда.
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: timeout},
	}
}

// GetUser получает пользователя по id.
func (c *Client) GetUser(ctx context.Context, id int) (User, error) {
	var u User
	err := c.do(ctx, http.MethodGet, "/users/"+strconv.Itoa(id), nil, http.StatusOK, &u)
	return u, err
}

// CreateUser создаёт пользователя.
func (c *Client) CreateUser(ctx context.Context, u User) (User, error) {
	body, err := json.Marshal(u)
	if err != nil {
		return User{}, err
	}
	var created User
	err = c.do(ctx, http.MethodPost, "/users", body, http.StatusCreated, &created)
	return created, err
}

// do — общий код всех запросов: построить запрос, отправить, проверить
// статус, декодировать ответ, корректно освободить соединение.
func (c *Client) do(ctx context.Context, method, path string, body []byte, wantStatus int, out any) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	// WithContext: отмена/дедлайн ctx прерывают запрос на любой стадии.
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		// Ошибка уже обёрнута в *url.Error: errors.Is(err, context.DeadlineExceeded)
		// и net.Error.Timeout() работают через неё.
		return err
	}
	defer func() {
		// Дочитываем остаток тела, иначе Transport не сможет вернуть
		// keep-alive соединение в пул и откроет новое на следующий запрос.
		// Лимит — чтобы не качать гигабайты ради переиспользования.
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
	}()

	switch resp.StatusCode {
	case wantStatus:
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("client: разбор ответа %s %s: %w", method, path, err)
		}
		return nil
	case http.StatusNotFound:
		return fmt.Errorf("%s %s: %w", method, path, ErrNotFound)
	default:
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &StatusError{Code: resp.StatusCode, Body: string(snippet)}
	}
}
