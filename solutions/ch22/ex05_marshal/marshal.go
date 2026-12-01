// Упражнение 22.5 — Свой JSON-кодировщик на reflect (решение)
package marshal

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrUnsupported — значение нельзя закодировать (канал, функция, комплексное
// число, map с нестроковыми ключами, NaN/±Inf).
var ErrUnsupported = errors.New("marshal: неподдерживаемое значение")

// Marshal кодирует v в JSON — для поддерживаемых значений результат
// совпадает с encoding/json.Marshal.
func Marshal(v any) ([]byte, error) {
	return appendValue(nil, reflect.ValueOf(v))
}

func appendValue(buf []byte, v reflect.Value) ([]byte, error) {
	if !v.IsValid() { // Marshal(nil)
		return append(buf, "null"...), nil
	}
	switch v.Kind() {
	case reflect.Bool:
		return strconv.AppendBool(buf, v.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.AppendInt(buf, v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.AppendUint(buf, v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("%w: %v", ErrUnsupported, f)
		}
		bits := 64
		if v.Kind() == reflect.Float32 {
			bits = 32
		}
		return appendFloat(buf, f, bits), nil
	case reflect.String:
		return appendString(buf, v.String()), nil
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return append(buf, "null"...), nil
		}
		return appendValue(buf, v.Elem())
	case reflect.Slice:
		if v.IsNil() {
			return append(buf, "null"...), nil // nil-срез — null, пустой — []
		}
		if v.Type().Elem().Kind() == reflect.Uint8 {
			// []byte, как и в encoding/json, — строка в base64.
			buf = append(buf, '"')
			buf = base64.StdEncoding.AppendEncode(buf, v.Bytes())
			return append(buf, '"'), nil
		}
		return appendArray(buf, v)
	case reflect.Array:
		return appendArray(buf, v)
	case reflect.Map:
		return appendMap(buf, v)
	case reflect.Struct:
		return appendStruct(buf, v)
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupported, v.Type())
}

// appendFloat повторяет формат encoding/json: обычная запись для «средних»
// чисел и экспоненциальная (1e+21, 1e-7) для очень больших и очень маленьких.
func appendFloat(buf []byte, f float64, bits int) []byte {
	format := byte('f')
	if abs := math.Abs(f); abs != 0 {
		if bits == 64 && (abs < 1e-6 || abs >= 1e21) ||
			bits == 32 && (float32(abs) < 1e-6 || float32(abs) >= 1e21) {
			format = 'e'
		}
	}
	start := len(buf)
	buf = strconv.AppendFloat(buf, f, format, -1, bits)
	if format == 'e' {
		// strconv пишет 1e-07, а JSON-кодировщик Go — 1e-7.
		n := len(buf) - start
		if n >= 4 && buf[len(buf)-4] == 'e' && buf[len(buf)-3] == '-' && buf[len(buf)-2] == '0' {
			buf[len(buf)-2] = buf[len(buf)-1]
			buf = buf[:len(buf)-1]
		}
	}
	return buf
}

func appendArray(buf []byte, v reflect.Value) ([]byte, error) {
	buf = append(buf, '[')
	for i := range v.Len() {
		if i > 0 {
			buf = append(buf, ',')
		}
		var err error
		if buf, err = appendValue(buf, v.Index(i)); err != nil {
			return nil, err
		}
	}
	return append(buf, ']'), nil
}

func appendMap(buf []byte, v reflect.Value) ([]byte, error) {
	if v.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("%w: ключ map типа %s", ErrUnsupported, v.Type().Key())
	}
	if v.IsNil() {
		return append(buf, "null"...), nil
	}
	// Порядок обхода map случаен, а вывод должен быть детерминированным —
	// как и encoding/json, сортируем ключи.
	keys := v.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
	buf = append(buf, '{')
	for i, k := range keys {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = appendString(buf, k.String())
		buf = append(buf, ':')
		var err error
		if buf, err = appendValue(buf, v.MapIndex(k)); err != nil {
			return nil, err
		}
	}
	return append(buf, '}'), nil
}

func appendStruct(buf []byte, v reflect.Value) ([]byte, error) {
	t := v.Type()
	buf = append(buf, '{')
	first := true
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if name == "" {
			name = f.Name
		}
		fv := v.Field(i)
		if hasOption(opts, "omitempty") && isEmpty(fv) {
			continue
		}
		if !first {
			buf = append(buf, ',')
		}
		first = false
		buf = appendString(buf, name)
		buf = append(buf, ':')
		var err error
		if buf, err = appendValue(buf, fv); err != nil {
			return nil, err
		}
	}
	return append(buf, '}'), nil
}

func hasOption(opts, name string) bool {
	for opts != "" {
		var o string
		o, opts, _ = strings.Cut(opts, ",")
		if o == name {
			return true
		}
	}
	return false
}

// isEmpty — правило omitempty из encoding/json: false, 0, "", nil-указатель
// и интерфейс, пустые срез, map, массив и строка. Структуры пустыми не
// считаются никогда.
func isEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Pointer, reflect.Interface:
		return v.IsZero()
	}
	return false
}

const hexDigits = "0123456789abcdef"

// appendString пишет строку в кавычках с экранированием по правилам JSON.
// Для совместимости с encoding/json (режим по умолчанию) экранируются также
// <, >, & и U+2028/U+2029.
func appendString(buf []byte, s string) []byte {
	buf = append(buf, '"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch {
			case c == '"' || c == '\\':
				buf = append(buf, '\\', c)
			case c == '\n':
				buf = append(buf, '\\', 'n')
			case c == '\r':
				buf = append(buf, '\\', 'r')
			case c == '\t':
				buf = append(buf, '\\', 't')
			case c < 0x20 || c == '<' || c == '>' || c == '&':
				buf = append(buf, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xF])
			default:
				buf = append(buf, c)
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			buf = append(buf, `�`...) // битый UTF-8 — символ замены
		case r == ' ' || r == ' ':
			buf = append(buf, '\\', 'u', '2', '0', '2', hexDigits[r&0xF])
		default:
			buf = append(buf, s[i:i+size]...)
		}
		i += size
	}
	return append(buf, '"')
}
