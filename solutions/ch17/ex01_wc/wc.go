// Упражнение 17.1 — Свой wc через io.Reader (решение)
package wc

import (
	"bufio"
	"errors"
	"io"
	"unicode"
)

// Counts — результат подсчёта.
type Counts struct {
	Lines int
	Words int
	Bytes int
	Runes int
}

// Count считает строки, слова, байты и руны во входном потоке.
//
// Ключевые решения:
//   - bufio.Reader читает из источника крупными блоками (по 4 КБ), а нам
//     отдаёт по руне. Он же склеивает руну, если источник разрезал её
//     на несколько Read — поэтому OneByteReader нам не страшен.
//   - Память O(1): в любой момент мы держим только буфер bufio.
//   - Слово считаем на переходе «пробел → не пробел» — флаг inWord.
func Count(r io.Reader) (Counts, error) {
	var c Counts
	br := bufio.NewReader(r)
	inWord := false
	for {
		ch, size, err := br.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return c, nil
			}
			// Возвращаем то, что успели насчитать, и саму ошибку.
			return c, err
		}
		c.Bytes += size
		c.Runes++ // некорректный байт → unicode.ReplacementChar, size=1: тоже одна руна
		if ch == '\n' {
			c.Lines++
		}
		if unicode.IsSpace(ch) {
			inWord = false
		} else if !inWord {
			inWord = true
			c.Words++
		}
	}
}
