package shortener

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	maxURLLen      = 2048
	defaultCodeLen = 7
	maxAttempts    = 5
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// Service — бизнес-логика сокращателя ссылок.
type Service struct {
	store Store
	gen   func() string
}

// NewService создаёт сервис. Генератор кодов — зависимость, которую
// тесты подменяют детерминированной функцией.
func NewService(store Store, gen func() string) *Service {
	if gen == nil {
		gen = randomCode
	}
	return &Service{store: store, gen: gen}
}

// randomCode генерирует код из crypto/rand.
//
// 256 % 62 != 0, поэтому простое b % 62 даёт небольшой перекос в пользу
// первых символов. Для коротких ссылок это не важно; для токенов
// безопасности пришлось бы отбрасывать байты >= 248 (rejection sampling).
func randomCode() string {
	var buf [defaultCodeLen]byte
	_, _ = rand.Read(buf[:]) // crypto/rand.Read не возвращает ошибок с Go 1.24
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf[:])
}

// Shorten создаёт короткую ссылку.
func (s *Service) Shorten(ctx context.Context, rawURL, customCode string) (Link, error) {
	u, err := validateURL(rawURL)
	if err != nil {
		return Link{}, err
	}

	if customCode != "" {
		if !validCode(customCode) {
			return Link{}, fmt.Errorf("%w: %q (нужно 3–32 символа из A-Z a-z 0-9 _ -)", ErrInvalidCode, customCode)
		}
		l := Link{Code: customCode, URL: u}
		if err := s.store.Save(ctx, l); err != nil {
			return Link{}, err
		}
		return l, nil
	}

	for range maxAttempts {
		l := Link{Code: s.gen(), URL: u}
		err := s.store.Save(ctx, l)
		if err == nil {
			return l, nil
		}
		if !errors.Is(err, ErrCodeTaken) {
			return Link{}, err
		}
		// Коллизия — пробуем другой код.
	}
	return Link{}, fmt.Errorf("не удалось сгенерировать уникальный код за %d попыток", maxAttempts)
}

func validateURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxURLLen {
		return "", fmt.Errorf("%w: пустой или длиннее %d символов", ErrInvalidURL, maxURLLen)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%w: допустимы только http и https", ErrInvalidURL)
	}
	if u.Host == "" {
		return "", fmt.Errorf("%w: не указан хост", ErrInvalidURL)
	}
	return raw, nil
}

func validCode(code string) bool {
	if len(code) < 3 || len(code) > 32 {
		return false
	}
	for i := range len(code) { // по байтам: любой не-ASCII байт сразу невалиден
		c := code[i]
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

// Resolve возвращает исходный URL и учитывает переход.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	l, err := s.store.Get(ctx, code)
	if err != nil {
		return "", err
	}
	// Ошибку счётчика не делаем фатальной для пользователя: ссылку
	// мы нашли, редирект важнее статистики. (Её стоило бы залогировать.)
	_ = s.store.IncrementHits(ctx, code)
	return l.URL, nil
}

// Stats возвращает информацию о ссылке.
func (s *Service) Stats(ctx context.Context, code string) (Link, error) {
	return s.store.Get(ctx, code)
}

// Delete удаляет ссылку.
func (s *Service) Delete(ctx context.Context, code string) error {
	return s.store.Delete(ctx, code)
}
