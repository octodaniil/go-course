// Упражнение 8.8 — Версии (решение)
package version

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ErrInvalid — строка не является корректной версией.
var ErrInvalid = errors.New("version: некорректная версия")

// Version — семантическая версия Major.Minor.Patch.
// Все поля сравнимы, поэтому Version можно сравнивать через == и использовать как ключ map.
type Version struct {
	Major, Minor, Patch int
}

// Parse разбирает строку вида "1.2.3" или "v1.2.3".
func Parse(s string) (Version, error) {
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("%w: %q", ErrInvalid, s)
	}
	var nums [3]int
	for i, p := range parts {
		if !isDigits(p) {
			return Version{}, fmt.Errorf("%w: %q", ErrInvalid, s)
		}
		n, err := strconv.Atoi(p)
		if err != nil { // например, переполнение int
			return Version{}, fmt.Errorf("%w: %q: %v", ErrInvalid, s, err)
		}
		nums[i] = n
	}
	return Version{nums[0], nums[1], nums[2]}, nil
}

// isDigits сообщает, что s непуста и состоит только из ASCII-цифр.
// Atoi одна не подходит: она принимает знак ("+3", "-1").
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// String возвращает версию в виде "v1.2.3".
// Получатель — ЗНАЧЕНИЕ: тогда String входит в набор методов и Version, и *Version,
// и fmt вызывает его при печати значения, указателя и элементов []Version.
func (v Version) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare сравнивает v и w: -1, если v < w; 0, если равны; +1, если v > w.
func (v Version) Compare(w Version) int {
	if c := cmp.Compare(v.Major, w.Major); c != 0 {
		return c
	}
	if c := cmp.Compare(v.Minor, w.Minor); c != 0 {
		return c
	}
	return cmp.Compare(v.Patch, w.Patch)
}

// Less сообщает, что v < w.
func (v Version) Less(w Version) bool {
	return v.Compare(w) < 0
}

// Sort сортирует версии по возрастанию.
func Sort(vs []Version) {
	// Метод-выражение Version.Compare имеет тип func(Version, Version) int —
	// ровно то, что ждёт slices.SortFunc. Обёртка-лямбда не нужна.
	slices.SortFunc(vs, Version.Compare)
}

// Unique возвращает версии без повторов в порядке первого появления.
func Unique(vs []Version) []Version {
	seen := make(map[Version]struct{}, len(vs)) // структура — ключ map, struct{} — 0 байт
	out := make([]Version, 0, len(vs))
	for _, v := range vs {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// LatestByMajor возвращает самую старшую версию для каждого Major.
func LatestByMajor(vs []Version) map[int]Version {
	latest := make(map[int]Version)
	for _, v := range vs {
		if cur, ok := latest[v.Major]; !ok || cur.Less(v) {
			latest[v.Major] = v
		}
	}
	return latest
}
