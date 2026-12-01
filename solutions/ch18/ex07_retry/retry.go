// Упражнение 18.7 — Клиент с повторами: backoff, GetBody, контекст (решение)
package retry

import (
	"context"
	"io"
	"net/http"
	"time"
)

// Policy — параметры повторов.
type Policy struct {
	MaxAttempts int           // всего попыток, включая первую
	BaseDelay   time.Duration // задержка перед первым повтором
	MaxDelay    time.Duration // потолок задержки (0 — без потолка)
}

// retryableStatus — статусы, которые обычно означают временную проблему:
// перегрузка (429, 503) или сбой прокси/шлюза (502, 504).
func retryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// Do отправляет запрос с повторами при временных сбоях.
func Do(ctx context.Context, c *http.Client, req *http.Request, p Policy) (*http.Response, error) {
	attempts := max(p.MaxAttempts, 1)
	// Тело без GetBody повторить нельзя: первая попытка его «съест».
	hasBody := req.Body != nil && req.Body != http.NoBody
	if hasBody && req.GetBody == nil {
		attempts = 1
	}

	delay := p.BaseDelay
	for attempt := 1; ; attempt++ {
		resp, err := c.Do(req.WithContext(ctx))

		// Отмена контекста — не временный сбой, а решение вызывающего.
		if err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		retry := err != nil || retryableStatus(resp.StatusCode)
		if !retry || attempt == attempts {
			// Успех, «окончательный» статус или последняя попытка:
			// отдаём как есть, тело ответа закроет вызывающий.
			return resp, err
		}
		if resp != nil {
			// Дочитываем (с лимитом) и закрываем — соединение вернётся в пул.
			io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
			resp.Body.Close()
		}

		// Ждём, но не дольше, чем живёт ctx. time.NewTimer + Stop, чтобы
		// таймер не жил после раннего выхода (с Go 1.23 его соберёт GC и так).
		if p.MaxDelay > 0 && delay > p.MaxDelay {
			delay = p.MaxDelay // потолок (в том числе если BaseDelay > MaxDelay)
		}
		t := time.NewTimer(delay)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return nil, ctx.Err()
		}

		delay *= 2 // экспоненциальный рост; потолок применяется перед ожиданием

		// Свежая копия тела для следующей попытки.
		if hasBody {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
	}
}
