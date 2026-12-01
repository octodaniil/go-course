// Упражнение 11.2 — Функциональные опции (эталонное решение)
package options

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Значения по умолчанию — в одном месте, их видно в документации.
const (
	DefaultPort     = 8080
	DefaultTimeout  = 30 * time.Second
	DefaultMaxConns = 100
)

// Server — сконфигурированный сервер. Поля скрыты: после создания
// конфигурацию нельзя случайно испортить.
type Server struct {
	host     string
	port     int
	timeout  time.Duration
	maxConns int
	tls      bool
	tags     []string
}

// Option настраивает Server. Возврат error позволяет опции проверить
// свой аргумент и сообщить о проблеме.
type Option func(*Server) error

// WithPort задаёт порт 1..65535.
func WithPort(port int) Option {
	return func(s *Server) error {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid port %d", port)
		}
		s.port = port
		return nil
	}
}

// WithTimeout задаёт положительный таймаут.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) error {
		if d <= 0 {
			return fmt.Errorf("invalid timeout %v", d)
		}
		s.timeout = d
		return nil
	}
}

// WithMaxConns задаёт положительный лимит соединений.
func WithMaxConns(n int) Option {
	return func(s *Server) error {
		if n <= 0 {
			return fmt.Errorf("invalid max conns %d", n)
		}
		s.maxConns = n
		return nil
	}
}

// WithTLS включает TLS.
func WithTLS() Option {
	return func(s *Server) error {
		s.tls = true
		return nil
	}
}

// WithTags добавляет метки. Опции применяются по порядку, поэтому
// несколько WithTags накапливаются.
func WithTags(tags ...string) Option {
	return func(s *Server) error {
		s.tags = append(s.tags, tags...)
		return nil
	}
}

// NewServer создаёт сервер: сначала значения по умолчанию, затем опции
// по порядку (более поздняя опция перекрывает более раннюю).
func NewServer(host string, opts ...Option) (*Server, error) {
	if host == "" {
		return nil, errors.New("empty host")
	}
	s := &Server{
		host:     host,
		port:     DefaultPort,
		timeout:  DefaultTimeout,
		maxConns: DefaultMaxConns,
	}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, fmt.Errorf("new server: %w", err)
		}
	}
	return s, nil
}

// Addr возвращает "host:port".
func (s *Server) Addr() string { return s.host + ":" + strconv.Itoa(s.port) }

// Timeout возвращает таймаут.
func (s *Server) Timeout() time.Duration { return s.timeout }

// MaxConns возвращает лимит соединений.
func (s *Server) MaxConns() int { return s.maxConns }

// TLS сообщает, включён ли TLS.
func (s *Server) TLS() bool { return s.tls }

// Tags возвращает КОПИЮ меток: отдав внутренний срез, мы позволили бы
// вызывающему коду менять состояние сервера в обход API.
func (s *Server) Tags() []string { return append([]string(nil), s.tags...) }

// URL возвращает адрес со схемой http или https.
func (s *Server) URL() string {
	scheme := "http"
	if s.tls {
		scheme = "https"
	}
	return scheme + "://" + s.Addr()
}
