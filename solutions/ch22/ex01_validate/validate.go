// Упражнение 22.1 — Валидатор структур по тегам (решение)
package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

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
	rv := reflect.ValueOf(v)
	// Указатель разыменовываем; nil-указатель — тоже «не структура».
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return ErrNotStruct
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ErrNotStruct
	}
	var errs []error
	if err := validateStruct(rv, "", &errs); err != nil {
		return err // ошибка в самом теге важнее нарушений: код написан неверно
	}
	return errors.Join(errs...) // nil, если нарушений нет
}

func validateStruct(rv reflect.Value, prefix string, errs *[]error) error {
	t := rv.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue // рефлексия не даст прочитать значение — и правильно
		}
		fv := rv.Field(i)
		path := prefix + f.Name

		if tag, ok := f.Tag.Lookup("validate"); ok && tag != "" {
			fe, err := checkField(fv, path, tag)
			if err != nil {
				return err
			}
			if fe != nil {
				*errs = append(*errs, fe)
			}
		}
		// Вложенная структура (не указатель) проверяется рекурсивно.
		if fv.Kind() == reflect.Struct {
			if err := validateStruct(fv, path+".", errs); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkField проверяет правила по порядку и возвращает первое нарушение.
func checkField(fv reflect.Value, path, tag string) (*FieldError, error) {
	for _, rule := range strings.Split(tag, ",") {
		name, arg, hasArg := strings.Cut(rule, "=")
		switch name {
		case "required":
			if hasArg {
				return nil, fmt.Errorf("%w: %s: у required не бывает аргумента", ErrBadTag, path)
			}
			if fv.IsZero() {
				return &FieldError{Field: path, Rule: rule}, nil
			}
		case "min", "max":
			limit, err := strconv.ParseInt(arg, 10, 64)
			if !hasArg || err != nil {
				return nil, fmt.Errorf("%w: %s: %q", ErrBadTag, path, rule)
			}
			n, ok := measure(fv)
			if !ok {
				return nil, fmt.Errorf("%w: %s: %s неприменимо к %s", ErrBadTag, path, name, fv.Kind())
			}
			if (name == "min" && n < limit) || (name == "max" && n > limit) {
				return &FieldError{Field: path, Rule: rule}, nil
			}
		default:
			return nil, fmt.Errorf("%w: %s: неизвестное правило %q", ErrBadTag, path, name)
		}
	}
	return nil, nil
}

// measure возвращает «размер» значения для min/max: длину строки в рунах,
// значение целого числа, длину среза/map/массива. Ветвимся по Kind, а не по
// типу, — поэтому именованные типы (type Age int) работают без доработок.
func measure(v reflect.Value) (int64, bool) {
	switch v.Kind() {
	case reflect.String:
		return int64(utf8.RuneCountInString(v.String())), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := v.Uint()
		if u > 1<<63-1 {
			return 1<<63 - 1, true // больше любого int64-лимита
		}
		return int64(u), true
	case reflect.Slice, reflect.Map, reflect.Array:
		return int64(v.Len()), true
	}
	return 0, false
}
