// Упражнение 17.4 — Свой MarshalJSON для enum и Duration (решение)
package jsonenum

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Priority — приоритет задачи.
type Priority int

const (
	Low Priority = iota
	Medium
	High
)

// names — единственный источник истины для имён: и String, и JSON берут их отсюда.
var names = map[Priority]string{Low: "low", Medium: "medium", High: "high"}

// String возвращает имя приоритета.
func (p Priority) String() string {
	if s, ok := names[p]; ok {
		return s
	}
	// strconv, а не fmt.Sprintf("%v", p): %v вызвал бы String() → бесконечная рекурсия.
	return "Priority(" + strconv.Itoa(int(p)) + ")"
}

// MarshalJSON кодирует приоритет как JSON-строку.
// Метод на значении: работает и для Priority, и для *Priority.
func (p Priority) MarshalJSON() ([]byte, error) {
	s, ok := names[p]
	if !ok {
		return nil, fmt.Errorf("jsonenum: неизвестный приоритет %d", int(p))
	}
	return json.Marshal(s) // json.Marshal сам поставит кавычки и экранирует
}

// UnmarshalJSON декодирует приоритет из JSON-строки.
// Метод на указателе: иначе мы бы меняли копию.
func (p *Priority) UnmarshalJSON(data []byte) error {
	var s string
	// null в string распакуется без ошибки (оставит ""), поэтому ниже
	// пустая строка тоже отвергается как неизвестное имя.
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("jsonenum: приоритет должен быть строкой: %w", err)
	}
	for v, name := range names {
		if strings.EqualFold(name, s) {
			*p = v
			return nil
		}
	}
	return fmt.Errorf("jsonenum: неизвестный приоритет %q", s)
}

// Duration — time.Duration, которая в JSON выглядит как "1m30s".
// Встраивание даёт все методы time.Duration (Seconds, String, ...) бесплатно.
type Duration struct {
	time.Duration
}

// MarshalJSON кодирует длительность как строку "1m30s".
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Duration.String())
}

// UnmarshalJSON принимает строку "1m30s" или число секунд.
func (d *Duration) UnmarshalJSON(data []byte) error {
	// Пробуем строку.
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		v, err := time.ParseDuration(s)
		if err != nil {
			return fmt.Errorf("jsonenum: длительность: %w", err)
		}
		d.Duration = v
		return nil
	}
	// Пробуем число секунд.
	var sec float64
	if err := json.Unmarshal(data, &sec); err != nil {
		return fmt.Errorf("jsonenum: длительность должна быть строкой или числом секунд, получено %s", data)
	}
	d.Duration = time.Duration(sec * float64(time.Second))
	return nil
}

// Task — задача с приоритетом и таймаутом.
type Task struct {
	Title    string   `json:"title"`
	Priority Priority `json:"priority"`
	Timeout  Duration `json:"timeout"`
	Tags     []string `json:"tags,omitempty"`
}
