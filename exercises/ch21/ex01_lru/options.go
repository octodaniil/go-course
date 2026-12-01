package lru

import "time"

// Option настраивает кэш (паттерн functional options).
type Option func(*options)

type options struct {
	now func() time.Time // источник времени; в тестах подменяется
}

func defaultOptions() options {
	return options{now: time.Now}
}

// WithClock подменяет источник текущего времени (для тестов TTL).
func WithClock(now func() time.Time) Option {
	return func(o *options) { o.now = now }
}

// Stats — счётчики работы кэша.
type Stats struct {
	Hits      uint64 // Get нашёл живое значение
	Misses    uint64 // Get не нашёл ключ или запись истекла
	Evictions uint64 // запись вытеснена из-за переполнения (не из-за TTL)
}
