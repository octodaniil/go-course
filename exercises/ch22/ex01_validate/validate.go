// Упражнение 22.1 — Валидатор структур по тегам
//
// Так устроены популярные валидаторы (go-playground/validator): правила
// записаны в тегах полей, а проверку выполняет рефлексия.
//
//	type User struct {
//		Name string   `validate:"required,min=2,max=10"`
//		Age  int      `validate:"min=18"`
//		Tags []string `validate:"max=3"`
//	}
//
// Реализуй Validate(v any) error:
//
//   - v — структура или указатель на структуру; иначе (в том числе nil и
//     nil-указатель) — ErrNotStruct.
//   - Правила перечислены через запятую в теге `validate` и проверяются по
//     порядку; для поля фиксируется ПЕРВОЕ нарушенное правило:
//     required — значение не нулевое (reflect.Value.IsZero);
//     min=N / max=N — для строк длина в РУНАХ, для целых (знаковых и
//     беззнаковых) — само значение, для срезов, map и массивов — длина.
//   - Нарушение — *FieldError{Field, Rule}, где Rule — правило целиком
//     ("min=2"), а Field — имя поля; для полей вложенных структур — путь
//     через точку ("Address.City"). Вложенные структуры (поле с Kind ==
//     Struct, не указатель) проверяются рекурсивно, даже если у них нет тега.
//   - Неэкспортируемые поля и поля без тега пропускаются.
//   - Результат: nil, если нарушений нет; иначе errors.Join всех *FieldError
//     в порядке полей.
//   - Ошибка в самом теге (неизвестное правило, min/max без числа или с не
//     числом, min/max для неподходящего вида, например bool) — вернуть
//     ошибку, оборачивающую ErrBadTag.
//
// Подсказка: rv := reflect.ValueOf(v); если rv.Kind() == reflect.Pointer —
// проверь rv.IsNil() и возьми rv.Elem(). Поля: t.NumField(), t.Field(i)
// (StructField: Name, Tag, IsExported()), rv.Field(i).
// Подсказка: ветвись по Kind, а не по типу: тогда `type Age int` работает сам.
// Подсказка: strings.Cut(rule, "=") разделит "min=2" на имя и аргумент.
package validate

import "errors"

var (
	// ErrNotStruct — Validate получила не структуру и не указатель на неё.
	ErrNotStruct = errors.New("validate: ожидалась структура или указатель на структуру")
	// ErrBadTag — в теге неизвестное правило или неверное число.
	ErrBadTag = errors.New("validate: неверный тег")
)

// FieldError — нарушение правила для одного поля.
type FieldError struct {
	Field string // путь к полю: "Name", "Address.City"
	Rule  string // нарушенное правило целиком: "required", "min=3"
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Rule }

// Validate проверяет поля структуры по тегам `validate:"..."`.
func Validate(v any) error {
	// TODO: реализуй
	_ = v
	return nil
}
