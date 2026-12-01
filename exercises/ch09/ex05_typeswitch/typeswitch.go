// Упражнение 9.5 — Type switch и type assertion
//
// Часть 1. Describe(v any) string — опиши значение по его динамическому типу:
//
//	nil                    -> "nil"
//	int 42                 -> "int: 42"
//	string "hi"            -> `string: "hi" (len 2)`   (длина в байтах, строка в %q)
//	bool true              -> "bool: true"
//	[]int{1,2,3}           -> "[]int with 3 elements"
//	error                  -> "error: <текст ошибки>"
//	fmt.Stringer           -> "stringer: <результат String()>"
//	int8/int16/int32/int64 -> "other int: <значение>"
//	всё остальное          -> "unknown: <тип>"  (тип — как печатает %T)
//
// Если значение одновременно error и Stringer — побеждает error.
//
// Часть 2. ToFloat(v any) (float64, bool) — приведи к float64 любой встроенный
// числовой тип (int, int8..int64, uint, uint8..uint64, float32, float64),
// а также любой тип, реализующий интерфейс Floater. Иначе — (0, false).
// Обрати внимание: type celsius float64 — это НЕ float64.
//
// Часть 3. Sum(values ...any) — сумма всех значений, которые удалось привести
// через ToFloat, и индексы тех, что не удалось (в порядке возрастания).
//
// Подсказка: switch x := v.(type) { ... }. В case с одним типом x имеет этот
// тип, в case с несколькими типами — тип исходного выражения (any).
// Подсказка: порядок case имеет значение.
package typeswitch

// Floater — любой тип, умеющий превращаться в float64.
type Floater interface {
	Float() float64
}

// Describe описывает значение произвольного типа.
func Describe(v any) string {
	// TODO: реализуй
	return ""
}

// ToFloat приводит числовые значения к float64.
func ToFloat(v any) (float64, bool) {
	// TODO: реализуй
	return 0, false
}

// Sum складывает приводимые значения и возвращает индексы пропущенных.
func Sum(values ...any) (sum float64, skipped []int) {
	// TODO: реализуй
	return 0, nil
}
