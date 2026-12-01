// Упражнение 9.5 — Type switch и type assertion (эталонное решение)
package typeswitch

import "fmt"

// Describe описывает значение произвольного типа.
func Describe(v any) string {
	// Порядок case важен: проверяются сверху вниз, срабатывает первый
	// подходящий. Тип, реализующий и error, и Stringer, попадёт в error,
	// потому что этот case стоит раньше.
	switch x := v.(type) {
	case nil:
		// Сюда попадает только nil-интерфейс (нет ни типа, ни значения).
		return "nil"
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string: %q (len %d)", x, len(x))
	case bool:
		return fmt.Sprintf("bool: %t", x)
	case []int:
		return fmt.Sprintf("[]int with %d elements", len(x))
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	case int8, int16, int32, int64:
		// В case с несколькими типами x имеет тип any (тип v),
		// поэтому печатаем через %v.
		return fmt.Sprintf("other int: %v", x)
	default:
		return fmt.Sprintf("unknown: %T", x)
	}
}

// Floater — любой тип, умеющий превращаться в float64.
type Floater interface {
	Float() float64
}

// ToFloat приводит числовые значения к float64.
func ToFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int8:
		return float64(x), true
	case int16:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint8:
		return float64(x), true
	case uint16:
		return float64(x), true
	case uint32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float32:
		return float64(x), true
	case float64:
		return x, true
	case Floater:
		// Утверждение к интерфейсу: подходит любой тип с методом Float().
		return x.Float(), true
	default:
		return 0, false
	}
}

// Sum складывает все значения, которые удаётся привести к float64, и
// возвращает индексы тех, что привести не удалось.
func Sum(values ...any) (sum float64, skipped []int) {
	for i, v := range values {
		f, ok := ToFloat(v)
		if !ok {
			skipped = append(skipped, i)
			continue
		}
		sum += f
	}
	return sum, skipped
}
