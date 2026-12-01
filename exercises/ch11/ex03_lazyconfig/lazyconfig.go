// Упражнение 11.3 — Ленивая инициализация
//
// Загружать конфигурацию в init() — плохая идея: она загрузится при любом
// импорте пакета, ошибку не вернуть, а тестировать неудобно. Сделаем ленивую
// и потокобезопасную загрузку.
//
// New(load) создаёт *Config и НЕ вызывает load.
//
// При первом обращении (Get или Keys) вызывается load — ровно ОДИН раз за
// всё время жизни Config, даже если Get одновременно вызывают 50 горутин.
//   - load вернул ошибку -> все Get/Keys возвращают "load config: <ошибка>"
//     (с %w), повторной загрузки нет;
//   - Get(key): ключа нет -> `get "<key>": missing key` (errors.Is(err, ErrMissing));
//   - Keys(): отсортированный список ключей.
//
// Loaded() — была ли уже выполнена загрузка (безопасно из любой горутины).
//
// Memo(f) — вернуть функцию, которая вызывает f только в первый раз, а
// дальше возвращает запомненный результат.
//
// Подсказка: sync.Once (поле once в структуре) — Do(func) выполняет функцию
// ровно один раз. Для Loaded подойдёт atomic.Bool.
// Подсказка: для Memo в стандартной библиотеке есть sync.OnceValues.
package lazyconfig

import (
	"errors"
	"sync"
	"sync/atomic"
)

// ErrMissing — ключа нет в конфигурации.
var ErrMissing = errors.New("missing key")

// Loader загружает конфигурацию.
type Loader func() (map[string]string, error)

// Config загружает данные при первом обращении.
type Config struct {
	load   Loader
	once   sync.Once
	loaded atomic.Bool
	data   map[string]string
	err    error
}

// New создаёт Config, не вызывая load.
func New(load Loader) *Config {
	// TODO: реализуй
	return &Config{}
}

// Get возвращает значение ключа.
func (c *Config) Get(key string) (string, error) {
	// TODO: реализуй
	return "", nil
}

// Keys возвращает отсортированный список ключей.
func (c *Config) Keys() ([]string, error) {
	// TODO: реализуй
	return nil, nil
}

// Loaded сообщает, выполнялась ли уже загрузка.
func (c *Config) Loaded() bool {
	// TODO: реализуй
	return false
}

// Memo возвращает функцию, вычисляющую f один раз.
func Memo(f func() (string, error)) func() (string, error) {
	// TODO: реализуй
	return f
}
