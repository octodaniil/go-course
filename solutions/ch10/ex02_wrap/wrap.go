// Упражнение 10.2 — Оборачивание ошибок (эталонное решение)
package wrap

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrPortRange   = errors.New("port out of range")
	ErrMissingPort = errors.New("missing port")
	ErrEmptyHost   = errors.New("empty host")
)

// ParsePort разбирает номер порта.
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		// Оборачиваем ошибку strconv: снаружи виден контекст, а
		// errors.Is(err, strconv.ErrSyntax) и errors.As(err, &*strconv.NumError)
		// продолжают работать.
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("parse port %q: %w", s, ErrPortRange)
	}
	return n, nil
}

// ParseAddr разбирает строку вида "host:port".
func ParseAddr(s string) (host string, port int, err error) {
	// LastIndex, а не Index: хост теоретически может содержать двоеточия.
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return "", 0, fmt.Errorf("parse addr %q: %w", s, ErrMissingPort)
	}
	host, portStr := s[:i], s[i+1:]
	if host == "" {
		return "", 0, fmt.Errorf("parse addr %q: %w", s, ErrEmptyHost)
	}
	port, err = ParsePort(portStr)
	if err != nil {
		// Каждый уровень добавляет свой контекст — получается читаемая
		// «трасса»: parse addr "x:abc": parse port "abc": strconv.Atoi: ...
		return "", 0, fmt.Errorf("parse addr %q: %w", s, err)
	}
	return host, port, nil
}

// Config — минимальная конфигурация.
type Config struct {
	Name string
	Host string
	Port int
}

// LoadConfig читает конфигурацию через read и разбирает строку "name=addr".
// Ошибка read оборачивается в "load config <name>: ...".
func LoadConfig(name string, read func(name string) (string, error)) (Config, error) {
	raw, err := read(name)
	if err != nil {
		return Config{}, fmt.Errorf("load config %s: %w", name, err)
	}
	key, addr, ok := strings.Cut(strings.TrimSpace(raw), "=")
	if !ok || key != "addr" {
		return Config{}, fmt.Errorf("load config %s: expected addr=host:port, got %q", name, raw)
	}
	host, port, err := ParseAddr(addr)
	if err != nil {
		return Config{}, fmt.Errorf("load config %s: %w", name, err)
	}
	return Config{Name: name, Host: host, Port: port}, nil
}
