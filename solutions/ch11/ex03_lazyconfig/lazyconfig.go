// Упражнение 11.3 — Ленивая инициализация (эталонное решение)
package lazyconfig

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
)

// ErrMissing — ключа нет в конфигурации.
var ErrMissing = errors.New("missing key")

// Loader загружает конфигурацию (из файла, сети, окружения...).
type Loader func() (map[string]string, error)

// Config загружает данные при первом обращении, а не при создании.
//
// Почему не init()? init выполняется при импорте пакета — всегда, даже если
// конфигурация не понадобится; ошибку из init не вернуть, только паника;
// и подменить загрузку в тестах трудно. Ленивая загрузка через sync.Once
// лишена этих недостатков и потокобезопасна.
type Config struct {
	load   Loader
	once   sync.Once
	loaded atomic.Bool
	data   map[string]string
	err    error
}

// New создаёт Config, НЕ вызывая load.
func New(load Loader) *Config {
	return &Config{load: load}
}

// ensure загружает данные ровно один раз. sync.Once гарантирует, что даже
// при одновременных вызовах из многих горутин load выполнится единожды,
// а остальные горутины дождутся его завершения. После Do все записи,
// сделанные внутри, видны всем горутинам — поэтому data и err можно
// читать без мьютекса.
func (c *Config) ensure() {
	c.once.Do(func() {
		defer c.loaded.Store(true)
		data, err := c.load()
		if err != nil {
			// Ошибку запоминаем: повторные Get вернут её же, а не
			// попытаются загрузить снова (так же ведёт себя sync.OnceValues).
			c.err = fmt.Errorf("load config: %w", err)
			return
		}
		c.data = data
	})
}

// Get возвращает значение ключа.
func (c *Config) Get(key string) (string, error) {
	c.ensure()
	if c.err != nil {
		return "", c.err
	}
	v, ok := c.data[key]
	if !ok {
		return "", fmt.Errorf("get %q: %w", key, ErrMissing)
	}
	return v, nil
}

// Keys возвращает отсортированный список ключей.
func (c *Config) Keys() ([]string, error) {
	c.ensure()
	if c.err != nil {
		return nil, c.err
	}
	keys := make([]string, 0, len(c.data))
	for k := range c.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

// Loaded сообщает, выполнялась ли уже загрузка. Атомарный флаг можно
// безопасно читать из любой горутины.
func (c *Config) Loaded() bool { return c.loaded.Load() }

// Memo превращает функцию в «вычисляемую один раз». Начиная с Go 1.21
// для этого есть готовые sync.OnceValue / sync.OnceValues.
func Memo(f func() (string, error)) func() (string, error) {
	return sync.OnceValues(f)
}
