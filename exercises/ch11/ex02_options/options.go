// Упражнение 11.2 — Функциональные опции
//
// Паттерн functional options позволяет конструктору иметь короткую сигнатуру
// для простого случая и при этом гибко настраиваться:
//
//	s, err := NewServer("localhost")                              // всё по умолчанию
//	s, err := NewServer("api", WithPort(443), WithTLS(), WithTags("prod"))
//
// NewServer(host, opts...):
//   - host == "" -> (nil, ошибка "empty host");
//   - сначала значения по умолчанию: порт DefaultPort, таймаут DefaultTimeout,
//     лимит DefaultMaxConns, TLS выключен, меток нет;
//   - затем опции ПО ПОРЯДКУ; если опция вернула ошибку — (nil, ошибка
//     "new server: <ошибка опции>").
//
// Опции (тип Option func(*Server) error):
//   - WithPort(p): p вне 1..65535 -> ошибка "invalid port <p>";
//   - WithTimeout(d): d <= 0 -> "invalid timeout <d>" (d печатается через %v);
//   - WithMaxConns(n): n <= 0 -> "invalid max conns <n>";
//   - WithTLS(): включает TLS;
//   - WithTags(tags...): ДОБАВЛЯЕТ метки (несколько вызовов накапливаются).
//
// Геттеры: Addr() "host:port", Timeout(), MaxConns(), TLS(), Tags() (возвращает
// КОПИЮ, чтобы снаружи нельзя было изменить сервер), URL() — "http://host:port"
// или "https://host:port", если включён TLS.
package options

import "time"

// Значения по умолчанию.
const (
	DefaultPort     = 8080
	DefaultTimeout  = 30 * time.Second
	DefaultMaxConns = 100
)

// Server — сконфигурированный сервер.
type Server struct {
	host     string
	port     int
	timeout  time.Duration
	maxConns int
	tls      bool
	tags     []string
}

// Option настраивает Server.
type Option func(*Server) error

// WithPort задаёт порт.
func WithPort(port int) Option {
	return func(s *Server) error {
		// TODO: реализуй
		return nil
	}
}

// WithTimeout задаёт таймаут.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) error {
		// TODO: реализуй
		return nil
	}
}

// WithMaxConns задаёт лимит соединений.
func WithMaxConns(n int) Option {
	return func(s *Server) error {
		// TODO: реализуй
		return nil
	}
}

// WithTLS включает TLS.
func WithTLS() Option {
	return func(s *Server) error {
		// TODO: реализуй
		return nil
	}
}

// WithTags добавляет метки.
func WithTags(tags ...string) Option {
	return func(s *Server) error {
		// TODO: реализуй
		return nil
	}
}

// NewServer создаёт сервер.
func NewServer(host string, opts ...Option) (*Server, error) {
	// TODO: реализуй
	return &Server{}, nil
}

// Addr возвращает "host:port".
func (s *Server) Addr() string {
	// TODO: реализуй
	return ""
}

// Timeout возвращает таймаут.
func (s *Server) Timeout() time.Duration {
	// TODO: реализуй
	return 0
}

// MaxConns возвращает лимит соединений.
func (s *Server) MaxConns() int {
	// TODO: реализуй
	return 0
}

// TLS сообщает, включён ли TLS.
func (s *Server) TLS() bool {
	// TODO: реализуй
	return false
}

// Tags возвращает копию меток.
func (s *Server) Tags() []string {
	// TODO: реализуй
	return nil
}

// URL возвращает адрес со схемой.
func (s *Server) URL() string {
	// TODO: реализуй
	return ""
}
