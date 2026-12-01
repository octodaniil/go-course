// Упражнение 7.4 — Сжатие RLE (решение)
package rle

import (
	"errors"
	"strconv"
	"strings"
)

// Compress сжимает s алгоритмом RLE.
func Compress(s string) string {
	runes := []rune(s) // работаем с символами, а не байтами
	var sb strings.Builder
	sb.Grow(len(s)) // результат не длиннее исходной строки в байтах
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		sb.WriteRune(runes[i])
		if n := j - i; n > 1 {
			sb.WriteString(strconv.Itoa(n))
		}
		i = j
	}
	return sb.String()
}

var (
	errNoSymbol  = errors.New("rle: число без символа")
	errBadLength = errors.New("rle: некорректная длина серии")
)

// Decompress восстанавливает строку, сжатую Compress.
func Decompress(s string) (string, error) {
	var sb strings.Builder
	var (
		cur    rune   // текущий символ
		hasCur bool   // есть ли незакрытый символ
		digits string // накопленные цифры длины
	)
	// flush дописывает текущий символ нужное число раз.
	flush := func() error {
		if !hasCur {
			return nil
		}
		n := 1
		if digits != "" {
			if digits[0] == '0' {
				return errBadLength // "a0", "a05"
			}
			var err error
			if n, err = strconv.Atoi(digits); err != nil || n < 2 {
				return errBadLength // "a1" или переполнение
			}
		}
		sb.WriteString(strings.Repeat(string(cur), n))
		digits = ""
		return nil
	}

	for _, r := range s {
		if r >= '0' && r <= '9' {
			if !hasCur {
				return "", errNoSymbol
			}
			digits += string(r) // цифр немного — конкатенация здесь допустима
			continue
		}
		if err := flush(); err != nil {
			return "", err
		}
		cur, hasCur = r, true
	}
	if err := flush(); err != nil {
		return "", err
	}
	return sb.String(), nil
}
