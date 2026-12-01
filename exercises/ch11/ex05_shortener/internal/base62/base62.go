// Package base62 кодирует числа в строки из символов 0-9a-zA-Z.
//
// Это часть упражнения 11.5. Пакет лежит в каталоге internal/, поэтому
// импортировать его могут только пакеты из дерева ex05_shortener.
//
// Encode(n) — запись n в системе счисления с основанием 62, цифры берутся из
// alphabet: 0 -> "0", 10 -> "a", 61 -> "Z", 62 -> "10", 100000 -> "q0U".
//
// Decode(s) — обратная операция. Ошибка ErrInvalid, если строка пустая,
// содержит символ не из alphabet или число не помещается в uint64.
//
// Подсказка: Encode — повторяй n%62 и n/=62, собирая символы с конца.
// Подсказка: переполнение при n*62+d проверяй ДО умножения:
// n > (math.MaxUint64-d)/62.
package base62

import "errors"

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// ErrInvalid — строка не является корректной записью в base62.
var ErrInvalid = errors.New("base62: invalid string")

// Encode переводит n в base62.
func Encode(n uint64) string {
	// TODO: реализуй
	return ""
}

// Decode переводит строку base62 в число.
func Decode(s string) (uint64, error) {
	// TODO: реализуй
	return 0, nil
}
