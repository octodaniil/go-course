// Упражнение 20.4 — Парсинг без аллокаций (решение)
package parse

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var errEmptyElement = errors.New("пустой элемент")

// SumInts суммирует числа, разделённые запятыми.
//
// Цикл «откусывания» через strings.Cut: каждая итерация берёт подстроку
// до запятой (это срез исходной строки, без копирования) и остаток.
func SumInts(s string) (int, error) {
	if strings.TrimSpace(s) == "" {
		return 0, nil
	}
	sum := 0
	for {
		elem, rest, found := strings.Cut(s, ",")
		elem = strings.TrimSpace(elem)
		if elem == "" {
			return 0, errEmptyElement
		}
		n, err := strconv.Atoi(elem) // на корректном входе не аллоцирует
		if err != nil {
			return 0, err
		}
		sum += n
		if !found {
			return sum, nil
		}
		s = rest
	}
}

// Field возвращает i-е поле строки, разделённой запятыми.
func Field(line string, i int) (string, bool) {
	if i < 0 {
		return "", false
	}
	for ; i > 0; i-- {
		_, rest, found := strings.Cut(line, ",")
		if !found {
			return "", false
		}
		line = rest
	}
	field, _, _ := strings.Cut(line, ",")
	return field, true
}

// ParseKV разбирает пары ключ=значение, разделённые ';'.
//
// Обрати внимание: fn получает подстроки исходной s. Если вызывающему
// нужно сохранить их надолго, а s — огромный буфер, стоит сделать
// strings.Clone, иначе маленькая подстрока удержит в памяти весь буфер.
func ParseKV(s string, fn func(key, value string)) error {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	for {
		pair, rest, more := strings.Cut(s, ";")
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			return fmt.Errorf("ожидалось key=value, получено %q", pair)
		}
		k = strings.TrimSpace(k)
		if k == "" {
			return fmt.Errorf("пустой ключ в %q", pair)
		}
		fn(k, strings.TrimSpace(v))
		if !more {
			return nil
		}
		s = rest
	}
}
