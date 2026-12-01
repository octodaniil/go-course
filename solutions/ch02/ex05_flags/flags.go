// Упражнение 2.5 — Битовые флаги прав доступа
//
// Эталонное решение.
package flags

// Perm — набор прав (как в Unix): каждый бит — отдельное право.
type Perm uint8

const (
	Exec  Perm = 1 << iota // 001
	Write                  // 010
	Read                   // 100
)

// Set включает биты f.
func Set(p, f Perm) Perm { return p | f }

// Clear выключает биты f. Оператор &^ (AND NOT, «сброс битов») есть
// не во всех языках: p &^ f == p & (^f).
func Clear(p, f Perm) Perm { return p &^ f }

// Toggle переключает биты f: включённые выключает, выключенные включает.
func Toggle(p, f Perm) Perm { return p ^ f }

// Has сообщает, включены ли ВСЕ биты f.
func Has(p, f Perm) bool {
	// Частая ошибка — писать p&f != 0: это «хотя бы один бит», а не «все».
	return p&f == f
}

// Format возвращает права в виде "rwx".
func Format(p Perm) string {
	// Собираем три байта и превращаем в строку. Каждый символ выбираем
	// отдельной проверкой бита.
	b := []byte("---")
	if Has(p, Read) {
		b[0] = 'r'
	}
	if Has(p, Write) {
		b[1] = 'w'
	}
	if Has(p, Exec) {
		b[2] = 'x'
	}
	return string(b)
}

// Mode упаковывает права владельца, группы и остальных в одно число,
// по 3 бита на каждого: owner — биты 8..6, group — 5..3, other — 2..0.
func Mode(owner, group, other Perm) uint16 {
	// Сначала расширяем до uint16, ПОТОМ сдвигаем: сдвиг uint8 на 6
	// потерял бы старшие биты.
	return uint16(owner&7)<<6 | uint16(group&7)<<3 | uint16(other&7)
}

// FormatMode возвращает строку вида "rwxr-xr--".
func FormatMode(m uint16) string {
	// &7 (маска 0b111) вырезает три младших бита после сдвига.
	owner := Perm(m >> 6 & 7)
	group := Perm(m >> 3 & 7)
	other := Perm(m & 7)
	return Format(owner) + Format(group) + Format(other)
}
