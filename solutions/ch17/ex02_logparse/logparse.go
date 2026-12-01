// Упражнение 17.2 — Разбор логов через bufio.Scanner (решение)
package logparse

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// ErrMalformed — признак некорректной строки лога.
var ErrMalformed = errors.New("некорректная строка лога")

// Stats — сводка по логу.
type Stats struct {
	Total   int
	ByLevel map[string]int
	First   time.Time
	Last    time.Time
	Errors  []string
}

var levels = map[string]bool{"DEBUG": true, "INFO": true, "WARN": true, "ERROR": true}

// maxLine — максимальная длина строки, которую готов принять Scanner.
const maxLine = 1 << 20 // 1 МБ

// Parse читает лог и возвращает статистику.
func Parse(r io.Reader) (Stats, error) {
	st := Stats{ByLevel: map[string]int{}}

	sc := bufio.NewScanner(r)
	// По умолчанию Scanner падает с bufio.ErrTooLong на строках длиннее 64 КБ.
	// Начинаем с маленького буфера, но разрешаем ему вырасти до maxLine.
	sc.Buffer(make([]byte, 0, 64*1024), maxLine)

	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Отделяем время и уровень; остаток — сообщение со всеми его пробелами.
		ts, rest, ok := strings.Cut(line, " ")
		if !ok {
			return st, fmt.Errorf("строка %d: %w: ожидалось «время уровень сообщение»", lineNo, ErrMalformed)
		}
		rest = strings.TrimLeft(rest, " ")
		level, msg, _ := strings.Cut(rest, " ")
		msg = strings.TrimSpace(msg)

		tm, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			// Оборачиваем ErrMalformed (%w), а исходную ошибку оставляем текстом.
			return st, fmt.Errorf("строка %d: %w: время: %v", lineNo, ErrMalformed, err)
		}
		if !levels[level] {
			return st, fmt.Errorf("строка %d: %w: неизвестный уровень %q", lineNo, ErrMalformed, level)
		}

		st.Total++
		st.ByLevel[level]++
		// Сравниваем через Before/After: записи могут идти не по порядку,
		// а == для time.Time сравнивает ещё и часовой пояс.
		if st.Total == 1 || tm.Before(st.First) {
			st.First = tm
		}
		if st.Total == 1 || tm.After(st.Last) {
			st.Last = tm
		}
		if level == "ERROR" {
			st.Errors = append(st.Errors, msg)
		}
	}
	// Ошибка чтения (или ErrTooLong) — Scan просто вернёт false, её надо спросить явно.
	if err := sc.Err(); err != nil {
		return st, fmt.Errorf("чтение лога после строки %d: %w", lineNo, err)
	}
	return st, nil
}
