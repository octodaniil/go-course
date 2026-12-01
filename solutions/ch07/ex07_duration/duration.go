// Упражнение 7.7 — Разбор длительности (решение)
package duration

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// units — единицы в обязательном порядке; индекс в строке задаёт порядок.
const units = "dhms"

// seconds — сколько секунд в каждой единице (в том же порядке, что units).
var seconds = [...]int{86400, 3600, 60, 1}

// Parse разбирает длительность вида "1d2h3m4s" и возвращает число секунд.
func Parse(s string) (int, error) {
	if s == "" {
		return 0, errors.New("duration: пустая строка")
	}
	total := 0
	prevUnit := -1 // индекс предыдущей единицы в units
	start := 0     // байтовый индекс начала текущего числа
	for i := 0; i < len(s); i++ {
		c := s[i] // байты: все допустимые символы — ASCII, остальное — ошибка
		if c >= '0' && c <= '9' {
			continue
		}
		u := strings.IndexByte(units, c)
		if u < 0 {
			return 0, fmt.Errorf("duration: недопустимый символ %q в %q", c, s)
		}
		if i == start {
			return 0, fmt.Errorf("duration: единица %q без числа в %q", c, s)
		}
		if u <= prevUnit {
			return 0, fmt.Errorf("duration: единица %q не на своём месте в %q", c, s)
		}
		n, err := strconv.Atoi(s[start:i])
		if err != nil {
			return 0, fmt.Errorf("duration: %w", err) // например, переполнение
		}
		total += n * seconds[u]
		prevUnit, start = u, i+1
	}
	if start != len(s) {
		return 0, fmt.Errorf("duration: число без единицы в конце %q", s)
	}
	return total, nil
}

// Format записывает число секунд в виде "1d2h3m4s".
func Format(sec int) string {
	if sec == 0 {
		return "0s"
	}
	var sb strings.Builder
	if sec < 0 {
		sb.WriteByte('-')
		sec = -sec
	}
	for i, per := range seconds {
		if n := sec / per; n > 0 {
			// strconv.Itoa + Builder — без разбора формата, как сделал бы fmt.Sprintf.
			sb.WriteString(strconv.Itoa(n))
			sb.WriteByte(units[i])
			sec %= per
		}
	}
	return sb.String()
}
