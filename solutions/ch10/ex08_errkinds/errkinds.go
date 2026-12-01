// Упражнение 10.8 — Классы ошибок и HTTP-статусы (эталонное решение)
package errkinds

import (
	"errors"
	"net/http"
	"strings"
)

// Kind — класс ошибки. Нижние слои (БД, валидация) знают, ЧТО случилось;
// верхний слой (HTTP) по классу решает, КАК ответить клиенту.
type Kind int

const (
	Other      Kind = iota // класс не указан
	NotFound               // объект не найден
	Invalid                // неверные входные данные
	Permission             // нет прав
	Internal               // внутренняя ошибка
)

var kindNames = [...]string{
	Other:      "other",
	NotFound:   "not found",
	Invalid:    "invalid",
	Permission: "permission denied",
	Internal:   "internal",
}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return "unknown"
	}
	return kindNames[k]
}

// Error — ошибка операции: какая операция, какой класс, какая причина.
// Похожая схема используется в крупных Go-проектах (например, upspin).
type Error struct {
	Op   string // операция, например "users.Get"
	Kind Kind
	Err  error // причина (может быть nil)
}

func (e *Error) Error() string {
	var parts []string
	if e.Op != "" {
		parts = append(parts, e.Op)
	}
	if e.Kind != Other {
		parts = append(parts, e.Kind.String())
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

func (e *Error) Unwrap() error { return e.Err }

// E — короткий конструктор.
func E(op string, kind Kind, err error) error {
	return &Error{Op: op, Kind: kind, Err: err}
}

// KindOf возвращает класс первой ошибки в цепочке, у которой он указан.
// Если внешний слой не знает класса (Other), смотрим глубже.
func KindOf(err error) Kind {
	var e *Error
	for errors.As(err, &e) {
		if e.Kind != Other {
			return e.Kind
		}
		err = e.Err // продолжаем поиск ниже найденной *Error
	}
	return Other
}

// HTTPStatus переводит ошибку в HTTP-статус.
func HTTPStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	switch KindOf(err) {
	case NotFound:
		return http.StatusNotFound
	case Invalid:
		return http.StatusBadRequest
	case Permission:
		return http.StatusForbidden
	default:
		// Неизвестные ошибки — 500, а их подробности не показываем клиенту.
		return http.StatusInternalServerError
	}
}

// PublicMessage — текст для клиента. Для 5xx — общий текст: детали
// внутренних ошибок (SQL, пути к файлам) наружу отдавать нельзя.
func PublicMessage(err error) string {
	if err == nil {
		return ""
	}
	if HTTPStatus(err) == http.StatusInternalServerError {
		return "internal error"
	}
	return KindOf(err).String()
}
