// Упражнение 17.7 — Конвертер CSV → JSON (решение)
package csvjson

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Convert читает CSV из r и пишет JSON-массив объектов в w.
//
// Ключевые решения:
//   - Порядок ключей: map[string]any при кодировании сортирует ключи, поэтому
//     объект собираем вручную, кодируя каждый ключ и значение через json.Marshal.
//     Так мы получаем правильное экранирование и сохраняем порядок колонок.
//   - Атомарность: всё пишется в bytes.Buffer и попадает в w одним Write
//     только после успешного разбора всего входа.
//   - Заголовок кодируем в JSON один раз, а не для каждой строки.
func Convert(r io.Reader, w io.Writer, comma rune) error {
	cr := csv.NewReader(r)
	if comma != 0 {
		cr.Comma = comma
	}
	// FieldsPerRecord == 0 (по умолчанию): число полей задаёт первая запись,
	// дальше csv.Reader сам вернёт ErrFieldCount с номером строки.
	cr.ReuseRecord = true // экономим аллокации: запись нам нужна только до следующего Read

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return errors.New("csvjson: пустой вход, нет заголовка")
	}
	if err != nil {
		return fmt.Errorf("csvjson: заголовок: %w", err)
	}

	keys := make([][]byte, len(header))
	seen := make(map[string]bool, len(header))
	for i, h := range header {
		h = strings.TrimSpace(h)
		if h == "" {
			return fmt.Errorf("csvjson: пустое имя колонки %d", i+1)
		}
		if seen[h] {
			return fmt.Errorf("csvjson: повторяющаяся колонка %q", h)
		}
		seen[h] = true
		k, err := json.Marshal(h)
		if err != nil {
			return err
		}
		keys[i] = k
	}

	var buf bytes.Buffer
	buf.WriteByte('[')
	for n := 0; ; n++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			// *csv.ParseError уже содержит номер строки: "record on line 4: wrong number of fields".
			return fmt.Errorf("csvjson: %w", err)
		}
		if n > 0 {
			buf.WriteByte(',')
		}
		buf.WriteByte('{')
		for i, cell := range rec {
			if i > 0 {
				buf.WriteByte(',')
			}
			buf.Write(keys[i])
			buf.WriteByte(':')
			v, err := json.Marshal(convertCell(cell))
			if err != nil {
				return fmt.Errorf("csvjson: ячейка %q: %w", cell, err)
			}
			buf.Write(v)
		}
		buf.WriteByte('}')
	}
	buf.WriteString("]\n")

	_, err = w.Write(buf.Bytes())
	return err
}

// convertCell определяет тип значения ячейки.
func convertCell(s string) any {
	if s == "" {
		return nil
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	// ParseFloat понимает "NaN", "Inf", "infinity" — но json.Marshal на них
	// вернёт ошибку (UnsupportedValueError). Оставляем такие значения строками.
	// Заметь: "9223372036854775808" не влезает в int64 и становится float64
	// с потерей точности — для настоящих данных лучше json.Number.
	if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsInf(f, 0) && !math.IsNaN(f) {
		return f
	}
	switch s {
	case "true":
		return true
	case "false":
		return false
	}
	return s
}
