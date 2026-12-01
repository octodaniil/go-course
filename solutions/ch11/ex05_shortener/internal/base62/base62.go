// Package base62 кодирует числа в строки из символов 0-9a-zA-Z.
//
// Пакет лежит в каталоге internal/, поэтому импортировать его могут только
// пакеты из дерева ex05_shortener. Это позволяет свободно менять его API:
// внешние пользователи от него не зависят.
package base62

import (
	"errors"
	"strings"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// ErrInvalid — строка не является корректной записью в base62.
var ErrInvalid = errors.New("base62: invalid string")

// Encode переводит n в base62. Encode(0) == "0".
func Encode(n uint64) string {
	if n == 0 {
		return "0"
	}
	var buf [11]byte // 62^11 > 2^64, больше 11 символов не понадобится
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = alphabet[n%62]
		n /= 62
	}
	return string(buf[i:])
}

// Decode — обратная операция. Пустая строка, чужие символы и переполнение
// uint64 — ошибка ErrInvalid.
func Decode(s string) (uint64, error) {
	if s == "" {
		return 0, ErrInvalid
	}
	var n uint64
	for i := 0; i < len(s); i++ {
		d := strings.IndexByte(alphabet, s[i])
		if d < 0 {
			return 0, ErrInvalid
		}
		// Проверка переполнения: n*62 + d не должно превысить MaxUint64.
		if n > (^uint64(0)-uint64(d))/62 {
			return 0, ErrInvalid
		}
		n = n*62 + uint64(d)
	}
	return n, nil
}
