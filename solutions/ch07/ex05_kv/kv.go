// Упражнение 7.5 — Парсер key=value (решение)
package kv

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse разбирает конфигурацию в map.
func Parse(s string) (map[string]string, error) {
	res := make(map[string]string)
	for i, line := range strings.Split(s, "\n") {
		lineNo := i + 1 // люди считают строки с единицы
		// TrimSpace убирает и пробелы, и '\r' из окончаний строк Windows.
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Cut режет по ПЕРВОМУ '=', поэтому значение может содержать '='.
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("строка %d: нет символа '='", lineNo)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			return nil, fmt.Errorf("строка %d: пустой ключ", lineNo)
		}
		if strings.HasPrefix(value, `"`) {
			// Unquote проверит закрывающую кавычку и обработает escape-последовательности
			// по правилам литералов Go.
			unq, err := strconv.Unquote(value)
			if err != nil {
				return nil, fmt.Errorf("строка %d: некорректная строка в кавычках %s: %v", lineNo, value, err)
			}
			value = unq
		}
		res[key] = value // повторный ключ просто перезапишется
	}
	return res, nil
}
