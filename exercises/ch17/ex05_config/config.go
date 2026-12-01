// Упражнение 17.5 — JSON-конфиг со значениями по умолчанию и валидацией
//
// Напиши загрузчик конфигурации сервиса из JSON.
//
//	{
//	  "addr": ":9000",
//	  "log_level": "debug",
//	  "timeout": "10s",
//	  "max_conns": 500,
//	  "tags": ["prod", "eu"],
//	  "db": {"dsn": "postgres://localhost/app", "pool": 20}
//	}
//
// Требования к Load(r):
//
//  1. Значения по умолчанию (Default()): addr ":8080", log_level "info",
//     timeout 5s, max_conns 100, db.pool 10. Поле, отсутствующее в JSON,
//     получает значение по умолчанию; присутствующее — значение из JSON
//     (даже если это 0 — тогда сработает валидация).
//  2. Неизвестные поля (опечатки вроде "max_con") → ошибка.
//  3. После JSON-объекта не должно быть ничего, кроме пробелов:
//     `{"addr":":1"} {"addr":":2"}` → ошибка.
//  4. Валидация. Каждое нарушение — отдельная ошибка, оборачивающая ErrInvalid
//     и упоминающая имя поля из JSON. Load возвращает ВСЕ нарушения сразу
//     (errors.Join), а не только первое:
//     - addr не пустой;
//     - log_level ∈ {debug, info, warn, error};
//     - 0 < timeout ≤ 1m;
//     - 1 ≤ max_conns ≤ 10000;
//     - db.dsn не пустой (обязательное поле, у него нет значения по умолчанию);
//     - 1 ≤ db.pool ≤ max_conns.
//  5. Синтаксическая ошибка JSON → ошибка, НЕ оборачивающая ErrInvalid.
//
// Тип Duration уже написан за тебя (см. упражнение 17.4) — используй как есть.
//
// Подсказка: самый простой способ сделать умолчания — заполнить структуру
// значениями по умолчанию и декодировать JSON поверх неё: Unmarshal трогает
// только поля, которые есть во входе.
// Подсказка: json.NewDecoder + DisallowUnknownFields; для пункта 3 попробуй
// декодировать второй раз и убедиться, что получил io.EOF.
// Подсказка: fmt.Errorf("%w: max_conns должно быть от 1 до 10000", ErrInvalid).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	// TODO: реализуй
	return Config{}
}

// Load читает, дополняет умолчаниями и валидирует конфигурацию.
func Load(r io.Reader) (*Config, error) {
	// TODO: реализуй
	return nil, nil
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
