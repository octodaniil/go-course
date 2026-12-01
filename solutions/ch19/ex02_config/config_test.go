package config

import (
	"errors"
	"testing"
	"time"
)

// env превращает map в функцию getenv — так тест не трогает настоящее окружение.
func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"APP_DSN": "postgres://localhost/db"}))
	if err != nil {
		t.Fatalf("Load вернула ошибку %v, ожидалось nil", err)
	}
	want := Config{
		Addr:     ":8080",
		DSN:      "postgres://localhost/db",
		Timeout:  5 * time.Second,
		Debug:    false,
		MaxConns: 10,
		LogLevel: "info",
	}
	if cfg != want {
		t.Errorf("Load (значения по умолчанию) = %+v, ожидалось %+v", cfg, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"APP_ADDR":      "127.0.0.1:9000",
		"APP_DSN":       "sqlite://file.db",
		"APP_TIMEOUT":   "250ms",
		"APP_DEBUG":     "true",
		"APP_MAX_CONNS": "42",
		"APP_LOG_LEVEL": "DEBUG",
	}))
	if err != nil {
		t.Fatalf("Load вернула ошибку %v, ожидалось nil", err)
	}
	want := Config{
		Addr:     "127.0.0.1:9000",
		DSN:      "sqlite://file.db",
		Timeout:  250 * time.Millisecond,
		Debug:    true,
		MaxConns: 42,
		LogLevel: "debug",
	}
	if cfg != want {
		t.Errorf("Load = %+v, ожидалось %+v", cfg, want)
	}
}

func TestLoadTrimsSpaces(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"APP_DSN":       "  dsn  ",
		"APP_MAX_CONNS": " 7 ",
	}))
	if err != nil {
		t.Fatalf("Load вернула ошибку %v", err)
	}
	if cfg.DSN != "dsn" || cfg.MaxConns != 7 {
		t.Errorf("пробелы вокруг значений должны обрезаться: DSN=%q MaxConns=%d", cfg.DSN, cfg.MaxConns)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantVar string
	}{
		{"нет DSN", map[string]string{}, "APP_DSN"},
		{"DSN из пробелов", map[string]string{"APP_DSN": "   "}, "APP_DSN"},
		{"плохой timeout", map[string]string{"APP_DSN": "x", "APP_TIMEOUT": "5 минут"}, "APP_TIMEOUT"},
		{"отрицательный timeout", map[string]string{"APP_DSN": "x", "APP_TIMEOUT": "-1s"}, "APP_TIMEOUT"},
		{"плохой debug", map[string]string{"APP_DSN": "x", "APP_DEBUG": "да"}, "APP_DEBUG"},
		{"плохой max conns", map[string]string{"APP_DSN": "x", "APP_MAX_CONNS": "много"}, "APP_MAX_CONNS"},
		{"нулевой max conns", map[string]string{"APP_DSN": "x", "APP_MAX_CONNS": "0"}, "APP_MAX_CONNS"},
		{"неизвестный уровень", map[string]string{"APP_DSN": "x", "APP_LOG_LEVEL": "verbose"}, "APP_LOG_LEVEL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(env(tt.env))
			if err == nil {
				t.Fatalf("Load(%v) вернула nil, ожидалась ошибка про %s", tt.env, tt.wantVar)
			}
			var ce *ConfigError
			if !errors.As(err, &ce) {
				t.Fatalf("ошибка %v должна быть (или оборачивать) *ConfigError", err)
			}
			if ce.Var != tt.wantVar {
				t.Errorf("ConfigError.Var = %q, ожидалось %q", ce.Var, tt.wantVar)
			}
			if ce.Error() == "" {
				t.Errorf("ConfigError.Error() вернул пустую строку")
			}
		})
	}
}
