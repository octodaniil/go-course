// Упражнение 17.5 — JSON-конфиг со значениями по умолчанию и валидацией (решение)
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// ErrInvalid оборачивается всеми ошибками валидации.
var ErrInvalid = errors.New("некорректная конфигурация")

// Config — конфигурация сервиса.
type Config struct {
	Addr     string   `json:"addr"`
	LogLevel string   `json:"log_level"`
	Timeout  Duration `json:"timeout"`
	MaxConns int      `json:"max_conns"`
	Tags     []string `json:"tags"`
	DB       DBConfig `json:"db"`
}

// DBConfig — настройки базы данных.
type DBConfig struct {
	DSN  string `json:"dsn"`
	Pool int    `json:"pool"`
}

// Default возвращает конфигурацию со значениями по умолчанию.
func Default() Config {
	return Config{
		Addr:     ":8080",
		LogLevel: "info",
		Timeout:  Duration(5 * time.Second),
		MaxConns: 100,
		DB:       DBConfig{Pool: 10},
	}
}

// Load читает, дополняет умолчаниями и валидирует конфигурацию.
func Load(r io.Reader) (*Config, error) {
	// Приём «умолчания + декодирование поверх»: Decode заполняет только те
	// поля, что есть во входе, остальные сохраняют значения из Default().
	// Явный 0 во входе перезапишет умолчание — и его поймает валидация.
	// (Указатели *int понадобились бы, только если бы 0 был допустимым
	// значением, отличным от «не задано».)
	cfg := Default()

	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // опечатки в конфиге — ошибка, а не тихое умолчание
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("config: разбор JSON: %w", err)
	}
	// Decoder читает поток значений; убеждаемся, что значение было одно.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("config: лишние данные после JSON-объекта")
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate проверяет все поля и возвращает все нарушения разом.
func (c *Config) Validate() error {
	var errs []error
	bad := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...))
	}

	if c.Addr == "" {
		bad("addr не должен быть пустым")
	}
	if !slices.Contains([]string{"debug", "info", "warn", "error"}, c.LogLevel) {
		bad("log_level %q: допустимо debug, info, warn, error", c.LogLevel)
	}
	if t := time.Duration(c.Timeout); t <= 0 || t > time.Minute {
		bad("timeout %v: должен быть в (0, 1m]", t)
	}
	if c.MaxConns < 1 || c.MaxConns > 10000 {
		bad("max_conns %d: должно быть от 1 до 10000", c.MaxConns)
	}
	if c.DB.DSN == "" {
		bad("db.dsn обязателен")
	}
	if c.DB.Pool < 1 || c.DB.Pool > c.MaxConns {
		bad("db.pool %d: должно быть от 1 до max_conns (%d)", c.DB.Pool, c.MaxConns)
	}
	// errors.Join(nil...) == nil, а errors.Is работает с каждой «веткой».
	return errors.Join(errs...)
}

// Duration — time.Duration, которая в JSON записывается строкой "5s". Готово.
type Duration time.Duration

// MarshalJSON кодирует длительность строкой.
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// UnmarshalJSON принимает строку в формате time.ParseDuration.
func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("длительность должна быть строкой вида \"5s\": %w", err)
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}
