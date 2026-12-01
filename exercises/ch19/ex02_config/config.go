// Упражнение 19.2 — Конфигурация из переменных окружения
//
// Реализуй Load, которая собирает Config из переменных окружения. Вместо прямого
// вызова os.Getenv функция получает getenv — это «инъекция зависимости»: в
// main передаём os.Getenv, а в тестах — подделку на основе map.
//
// Переменные (пробелы вокруг значения обрезаются strings.TrimSpace):
//
//	APP_ADDR       Addr     string         по умолчанию ":8080"
//	APP_DSN        DSN      string         ОБЯЗАТЕЛЬНА (пустая строка — ошибка)
//	APP_TIMEOUT    Timeout  time.Duration  по умолчанию 5s; формат time.ParseDuration; < 0 — ошибка
//	APP_DEBUG      Debug    bool           по умолчанию false; формат strconv.ParseBool
//	APP_MAX_CONNS  MaxConns int            по умолчанию 10; должно быть > 0
//	APP_LOG_LEVEL  LogLevel string         по умолчанию "info"; допустимо debug/info/warn/error
//	                                       в любом регистре, в Config хранится в нижнем
//
// Пустая (или из одних пробелов) переменная считается не заданной.
//
// При любой проблеме верни *ConfigError (можно обёрнутую) с именем переменной
// в поле Var и понятным описанием в Err.
//
// Пример:
//
//	cfg, err := Load(os.Getenv)
//
// Подсказка: заведи маленькие хелперы вида
// str(name, def string) string — тогда Load будет читаться как список полей.
package config

import "time"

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
	Var string // имя переменной, например "APP_TIMEOUT"
	Err error  // что именно не так
}

func (e *ConfigError) Error() string {
	// TODO: реализуй, например: "config: APP_TIMEOUT: <описание>"
	return ""
}

func (e *ConfigError) Unwrap() error { return e.Err }

// Load читает конфигурацию через getenv.
func Load(getenv func(string) string) (Config, error) {
	// TODO: реализуй
	return Config{}, nil
}
