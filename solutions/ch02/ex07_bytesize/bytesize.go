// Упражнение 2.7 — Размеры в байтах
//
// Эталонное решение.
package bytesize

import "fmt"

// Пропускаем значение iota == 0 через _, а дальше каждая строка повторяет
// выражение 1 << (10 * iota) с увеличенным iota: 1<<10, 1<<20, ...
// Константы нетипизированные, поэтому их можно сравнивать с uint64,
// int, float64 — с чем угодно, во что они помещаются.
const (
	_   = 1 << (10 * iota)
	KiB // 1 << 10
	MiB // 1 << 20
	GiB // 1 << 30
	TiB // 1 << 40
	PiB // 1 << 50
	EiB // 1 << 60
)

// Format возвращает размер в человекочитаемом виде.
func Format(n uint64) string {
	// Выбираем самую крупную единицу, которая не больше n.
	// Проверки идут от большего к меньшему — порядок важен!
	var unit uint64
	var name string
	switch {
	case n >= EiB:
		unit, name = EiB, "EiB"
	case n >= PiB:
		unit, name = PiB, "PiB"
	case n >= TiB:
		unit, name = TiB, "TiB"
	case n >= GiB:
		unit, name = GiB, "GiB"
	case n >= MiB:
		unit, name = MiB, "MiB"
	case n >= KiB:
		unit, name = KiB, "KiB"
	default:
		// Байты печатаем целым числом — дробных байтов не бывает.
		return fmt.Sprintf("%d B", n)
	}
	// Делим во float64, иначе 1536/1024 в целых даст 1, а не 1.5.
	return fmt.Sprintf("%.1f %s", float64(n)/float64(unit), name)
}

// UnitSize возвращает размер единицы измерения по её названию.
func UnitSize(name string) (uint64, bool) {
	switch name {
	case "B":
		return 1, true
	case "KiB":
		return KiB, true
	case "MiB":
		return MiB, true
	case "GiB":
		return GiB, true
	case "TiB":
		return TiB, true
	case "PiB":
		return PiB, true
	case "EiB":
		return EiB, true
	}
	return 0, false
}
