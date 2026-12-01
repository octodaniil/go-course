// Упражнение 19.2 — Конфигурация из переменных окружения (решение)
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Config — конфигурация сервиса.
type Config struct {
	Addr     string
	DSN      string
	Timeout  time.Duration
	Debug    bool
	MaxConns int
	LogLevel string
}

// ConfigError описывает проблему с конкретной переменной окружения.
type ConfigError struct {
	Var string
	Err error
}

func (e *ConfigError) Error() string { return fmt.Sprintf("config: %s: %v", e.Var, e.Err) }

func (e *ConfigError) Unwrap() error { return e.Err }

// Load читает конфигурацию через getenv.
//
// Мы не пытаемся собрать все ошибки сразу — возвращаем первую. Для конфигурации
// это нормально: сервис всё равно не стартует, а сообщение получается коротким.
// (Собрать всё можно через errors.Join — хорошее самостоятельное улучшение.)
func Load(getenv func(string) string) (Config, error) {
	get := func(name string) string { return strings.TrimSpace(getenv(name)) }

	cfg := Config{
		Addr:     ":8080",
		Timeout:  5 * time.Second,
		MaxConns: 10,
		LogLevel: "info",
	}

	if v := get("APP_ADDR"); v != "" {
		cfg.Addr = v
	}

	cfg.DSN = get("APP_DSN")
	if cfg.DSN == "" {
		return Config{}, &ConfigError{Var: "APP_DSN", Err: errors.New("обязательная переменная не задана")}
	}

	if v := get("APP_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, &ConfigError{Var: "APP_TIMEOUT", Err: err}
		}
		if d < 0 {
			return Config{}, &ConfigError{Var: "APP_TIMEOUT", Err: fmt.Errorf("отрицательная длительность %v", d)}
		}
		cfg.Timeout = d
	}

	if v := get("APP_DEBUG"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, &ConfigError{Var: "APP_DEBUG", Err: err}
		}
		cfg.Debug = b
	}

	if v := get("APP_MAX_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, &ConfigError{Var: "APP_MAX_CONNS", Err: err}
		}
		if n <= 0 {
			return Config{}, &ConfigError{Var: "APP_MAX_CONNS", Err: fmt.Errorf("должно быть > 0, получено %d", n)}
		}
		cfg.MaxConns = n
	}

	if v := get("APP_LOG_LEVEL"); v != "" {
		lvl := strings.ToLower(v)
		switch lvl {
		case "debug", "info", "warn", "error":
			cfg.LogLevel = lvl
		default:
			return Config{}, &ConfigError{Var: "APP_LOG_LEVEL", Err: fmt.Errorf("неизвестный уровень %q", v)}
		}
	}

	return cfg, nil
}
