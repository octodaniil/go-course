// Упражнение 10.8 — Классы ошибок и HTTP-статусы
//
// В реальном сервисе ошибка рождается глубоко (в репозитории, в БД), а
// решение «какой HTTP-статус вернуть» принимается наверху. Свяжем их через
// класс ошибки Kind.
//
// Kind.String(): Other -> "other", NotFound -> "not found", Invalid -> "invalid",
// Permission -> "permission denied", Internal -> "internal", прочие -> "unknown".
//
// *Error{Op, Kind, Err}:
//   - Error() — непустые части через ": " в порядке Op, Kind (если не Other),
//     Err.Error() (если Err != nil). Пример: "users.Get: not found: EOF";
//   - Unwrap() возвращает Err.
//
// E(op, kind, err) — конструктор, возвращает error (*Error).
//
// KindOf(err) — класс первой *Error в цепочке, у которой Kind != Other.
// Если внешняя *Error имеет Kind == Other, ищи дальше в её Err. Ничего не
// нашлось — Other.
//
// HTTPStatus(err): nil -> 200, NotFound -> 404, Invalid -> 400,
// Permission -> 403, всё остальное -> 500.
//
// PublicMessage(err): nil -> ""; для статуса 500 -> "internal error"
// (детали наружу не отдаём!); иначе — KindOf(err).String().
//
// Подсказка: errors.As в цикле: нашёл *Error — проверь Kind, если Other —
// продолжай поиск с e.Err.
// Подсказка: константы статусов есть в net/http: http.StatusNotFound и т.д.
package errkinds

// Kind — класс ошибки.
type Kind int

const (
	Other      Kind = iota // класс не указан
	NotFound               // объект не найден
	Invalid                // неверные входные данные
	Permission             // нет прав
	Internal               // внутренняя ошибка
)

func (k Kind) String() string {
	// TODO: реализуй
	return ""
}

// Error — ошибка операции.
type Error struct {
	Op   string
	Kind Kind
	Err  error
}

func (e *Error) Error() string {
	// TODO: реализуй
	return ""
}

func (e *Error) Unwrap() error {
	// TODO: реализуй
	return nil
}

// E — короткий конструктор.
func E(op string, kind Kind, err error) error {
	// TODO: реализуй
	return &Error{}
}

// KindOf возвращает класс ошибки.
func KindOf(err error) Kind {
	// TODO: реализуй
	return Other
}

// HTTPStatus переводит ошибку в HTTP-статус.
func HTTPStatus(err error) int {
	// TODO: реализуй
	return 0
}

// PublicMessage — текст ошибки для клиента.
func PublicMessage(err error) string {
	// TODO: реализуй
	return ""
}
