// Упражнение 2.5 — Битовые флаги прав доступа
//
// Права доступа в Unix — это три бита: r (чтение, 4), w (запись, 2), x (исполнение, 1).
// Константы Exec, Write, Read уже объявлены через iota.
//
//  1. Set(p, f) — включить биты f;  Clear(p, f) — выключить;  Toggle(p, f) —
//     переключить.  Set(Read, Write) == Read|Write;  Clear(7, Read|Exec) == Write.
//
//  2. Has(p, f) bool — true, если в p включены ВСЕ биты f:
//     Has(Read|Write, Read) == true;  Has(Read, Read|Write) == false.
//
// 3. Format(p) string — "rwx", "r-x", "---" и т.д.
//
//  4. Mode(owner, group, other Perm) uint16 — упаковать три набора прав в число:
//     owner занимает биты 8..6, group — 5..3, other — 2..0.
//     Mode(Read|Write|Exec, Read|Exec, Read) == 0o754.
//
// 5. FormatMode(m uint16) string — обратно в строку: 0o754 → "rwxr-xr--".
//
// Проверка: go test ./exercises/ch02/ex05_flags
//
// Подсказка: операторы | (ИЛИ), & (И), ^ (исключающее ИЛИ), &^ (сброс битов),
// << и >> (сдвиги).
// Подсказка: чтобы достать 3 бита, сдвинь их вправо и наложи маску & 7.
// Подсказка: перед сдвигом влево на 6 расширь uint8 до uint16, иначе биты потеряются.
package flags

// Perm — набор прав (как в Unix): каждый бит — отдельное право.
type Perm uint8

const (
	Exec  Perm = 1 << iota // 001
	Write                  // 010
	Read                   // 100
)

// Set включает биты f.
func Set(p, f Perm) Perm {
	// TODO: реализуй
	return 0
}

// Clear выключает биты f.
func Clear(p, f Perm) Perm {
	// TODO: реализуй
	return 0
}

// Toggle переключает биты f.
func Toggle(p, f Perm) Perm {
	// TODO: реализуй
	return 0
}

// Has сообщает, включены ли ВСЕ биты f.
func Has(p, f Perm) bool {
	// TODO: реализуй
	return false
}

// Format возвращает права в виде "rwx".
func Format(p Perm) string {
	// TODO: реализуй
	return ""
}

// Mode упаковывает права владельца, группы и остальных в одно число.
func Mode(owner, group, other Perm) uint16 {
	// TODO: реализуй
	return 0
}

// FormatMode возвращает строку вида "rwxr-xr--".
func FormatMode(m uint16) string {
	// TODO: реализуй
	return ""
}
