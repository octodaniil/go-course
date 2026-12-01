// Упражнение 8.8 — Версии
//
// Реализуй тип Version — семантическую версию вида v1.2.3 (Major.Minor.Patch). Упражнение
// проверяет темы главы: сравнимые структуры (==, ключи map), выбор получателя для String(),
// методы-выражения.
//
// Требования:
//   - Parse(s) разбирает "1.2.3" или "v1.2.3" (префикс — только строчная v). Ровно три части
//     через точку, каждая — непустая последовательность десятичных цифр ('0'..'9'). Иначе —
//     ошибка, для которой errors.Is(err, ErrInvalid) == true. Примеры неверных строк:
//     "", "1.2", "1.2.3.4", "1.x.3", "1..3", "-1.2.3", "1.2.+3", "V1.2.3".
//   - String() возвращает "v<Major>.<Minor>.<Patch>". ВАЖНО: fmt должен вызывать его и для
//     значения Version, и для *Version, и для элементов []Version. Подумай, какой нужен получатель.
//   - Compare(w) возвращает -1, 0 или +1 (сравнение по Major, затем Minor, затем Patch);
//     Less(w) — true, если v < w.
//   - Sort(vs) сортирует срез по возрастанию. Используй slices.SortFunc и метод-выражение
//     Version.Compare — оно уже имеет нужную сигнатуру func(a, b Version) int.
//   - Unique(vs) возвращает новый срез без повторов, сохраняя порядок первого появления;
//     входной срез менять нельзя. Version сравнима — значит, может быть ключом map.
//   - LatestByMajor(vs) возвращает map: Major → самая старшая версия с этим Major.
//
// Пример:
//
//	v, _ := Parse("v1.10.0")
//	fmt.Println(v)                     // v1.10.0
//	v.Less(Version{1, 9, 0})           // false: 10 > 9 (а строки сравнили бы иначе!)
//	Unique([]Version{{1, 0, 0}, {1, 0, 0}}) // [v1.0.0]
//
// Подсказка: strings.TrimPrefix, strings.Split, strconv.Atoi. Но Atoi принимает знак ("+3",
// "-1"), поэтому сначала проверь, что в части только цифры.
// Подсказка: cmp.Compare(a, b) сравнивает два числа и возвращает -1/0/+1.
// Подсказка: fmt.Errorf("%w: ...", ErrInvalid, ...) оборачивает ошибку для errors.Is.
package version

import "errors"

// ErrInvalid — строка не является корректной версией.
var ErrInvalid = errors.New("version: некорректная версия")

// Version — семантическая версия Major.Minor.Patch.
type Version struct {
	Major, Minor, Patch int
}

// Parse разбирает строку вида "1.2.3" или "v1.2.3".
func Parse(s string) (Version, error) {
	// TODO: реализуй
	return Version{}, nil
}

// String возвращает версию в виде "v1.2.3".
// TODO: выбери правильный получатель (сейчас — указатель, и это ловушка).
func (v *Version) String() string {
	// TODO: реализуй
	return ""
}

// Compare сравнивает v и w: -1, если v < w; 0, если равны; +1, если v > w.
func (v Version) Compare(w Version) int {
	// TODO: реализуй
	return 0
}

// Less сообщает, что v < w.
func (v Version) Less(w Version) bool {
	// TODO: реализуй
	return false
}

// Sort сортирует версии по возрастанию.
func Sort(vs []Version) {
	// TODO: реализуй
}

// Unique возвращает версии без повторов в порядке первого появления.
func Unique(vs []Version) []Version {
	// TODO: реализуй
	return nil
}

// LatestByMajor возвращает самую старшую версию для каждого Major.
func LatestByMajor(vs []Version) map[int]Version {
	// TODO: реализуй
	return nil
}
