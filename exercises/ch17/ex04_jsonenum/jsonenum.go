// Упражнение 17.4 — Свой MarshalJSON для enum и Duration
//
// По умолчанию encoding/json превращает «перечисление» на int в число
// ("priority": 2), а time.Duration — в наносекунды ("timeout": 90000000000).
// В API так делать не стоит: числа непонятны людям и ломаются при изменении
// порядка констант. Научи типы сериализоваться по-человечески.
//
// 1. Priority — перечисление Low/Medium/High.
//   - String() → "low", "medium", "high"; для неизвестного значения —
//     "Priority(N)", например "Priority(7)".
//   - MarshalJSON → JSON-строка: "low"/"medium"/"high". Неизвестное
//     значение → ошибка (не молча "Priority(7)"!).
//   - UnmarshalJSON принимает JSON-строку без учёта регистра ("HIGH", "High").
//     Не строка (число, null, объект) или неизвестное имя → ошибка.
//
// 2. Duration — обёртка над time.Duration.
//   - MarshalJSON → JSON-строка в формате time.Duration.String(): "1m30s".
//   - UnmarshalJSON принимает:
//   - строку в формате time.ParseDuration: "1m30s", "250ms";
//   - число — количество СЕКУНД (может быть дробным): 90 → 90s, 0.5 → 500ms.
//     Иначе → ошибка.
//
// 3. Task — структура, которая использует оба типа. Её теги уже заданы —
// после твоей работы json.Marshal(Task{...}) должен давать
//
//	{"title":"deploy","priority":"high","timeout":"1m30s"}
//
// Подсказка: внутри MarshalJSON удобно вызвать json.Marshal(строка) — он сам
// расставит кавычки и экранирование.
// Подсказка: UnmarshalJSON должен быть на УКАЗАТЕЛЕ (*Priority), MarshalJSON —
// на значении (Priority): тогда сработает и для значений, и для указателей.
// Подсказка: чтобы понять, строка пришла или число, можно сначала
// попробовать json.Unmarshal в string, затем в float64.
package jsonenum

import (
	"errors"
	"time"
)

// Priority — приоритет задачи.
type Priority int

const (
	Low Priority = iota
	Medium
	High
)

// String возвращает имя приоритета.
func (p Priority) String() string {
	// TODO: реализуй
	return ""
}

// MarshalJSON кодирует приоритет как JSON-строку.
func (p Priority) MarshalJSON() ([]byte, error) {
	// TODO: реализуй
	return nil, errors.New("не реализовано")
}

// UnmarshalJSON декодирует приоритет из JSON-строки.
func (p *Priority) UnmarshalJSON(data []byte) error {
	// TODO: реализуй
	return nil
}

// Duration — time.Duration, которая в JSON выглядит как "1m30s".
type Duration struct {
	time.Duration
}

// MarshalJSON кодирует длительность как строку "1m30s".
func (d Duration) MarshalJSON() ([]byte, error) {
	// TODO: реализуй
	return nil, errors.New("не реализовано")
}

// UnmarshalJSON принимает строку "1m30s" или число секунд.
func (d *Duration) UnmarshalJSON(data []byte) error {
	// TODO: реализуй
	return nil
}

// Task — задача с приоритетом и таймаутом.
type Task struct {
	Title    string   `json:"title"`
	Priority Priority `json:"priority"`
	Timeout  Duration `json:"timeout"`
	Tags     []string `json:"tags,omitempty"`
}
