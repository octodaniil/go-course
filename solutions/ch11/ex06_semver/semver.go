// Упражнение 11.6 — Семантическое версионирование (эталонное решение)
package semver

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalid — строка не является версией вида vMAJOR.MINOR.PATCH[-PRE].
var ErrInvalid = errors.New("invalid semantic version")

// Version — семантическая версия, как её понимает Go-модуль.
type Version struct {
	Major, Minor, Patch int
	Pre                 string // пре-релиз без дефиса: "rc.1", "beta"
}

// Parse разбирает "v1.2.3" или "v1.2.3-rc.1".
func Parse(s string) (Version, error) {
	fail := func() (Version, error) { return Version{}, fmt.Errorf("parse %q: %w", s, ErrInvalid) }

	rest, ok := strings.CutPrefix(s, "v")
	if !ok {
		return fail()
	}
	core, pre, hasPre := strings.Cut(rest, "-")
	if hasPre && !validPre(pre) {
		return fail()
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return fail()
	}
	var nums [3]int
	for i, p := range parts {
		n, ok := parseNum(p)
		if !ok {
			return fail()
		}
		nums[i] = n
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2], Pre: pre}, nil
}

// parseNum принимает только десятичные числа без знака и без ведущих нулей
// (так требует спецификация semver: "01" — некорректно).
func parseNum(s string) (int, bool) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// validPre: идентификаторы через точку, непустые, из [0-9A-Za-z-].
func validPre(pre string) bool {
	for _, id := range strings.Split(pre, ".") {
		if id == "" {
			return false
		}
		for _, r := range id {
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-') {
				return false
			}
		}
	}
	return true
}

// String — обратное к Parse.
func (v Version) String() string {
	s := fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	return s
}

// Compare возвращает -1, 0 или +1 по правилам semver.
func Compare(a, b Version) int {
	if c := cmp.Compare(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Patch, b.Patch); c != 0 {
		return c
	}
	return comparePre(a.Pre, b.Pre)
}

// comparePre: версия без пре-релиза СТАРШЕ версии с пре-релизом
// (v1.0.0-rc.1 < v1.0.0). Идентификаторы сравниваются слева направо:
// числовые — как числа, числовой младше буквенного, буквенные — как строки;
// при равном префиксе короче — младше.
func comparePre(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if c := compareIdent(as[i], bs[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(as), len(bs))
}

func compareIdent(a, b string) int {
	an, aNum := parseNum(a)
	bn, bNum := parseNum(b)
	switch {
	case aNum && bNum:
		return cmp.Compare(an, bn)
	case aNum:
		return -1
	case bNum:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// Latest выбирает наибольшую из корректных версий; некорректные строки
// пропускаются. Если стабильных (без Pre) версий нет — учитываются и
// пре-релизы. Если корректных версий нет вовсе — ("", false).
// Похожим образом `go get pkg@latest` предпочитает стабильные релизы.
func Latest(tags []string) (string, bool) {
	var best, bestPre *Version
	for _, t := range tags {
		v, err := Parse(t)
		if err != nil {
			continue
		}
		if v.Pre == "" {
			if best == nil || Compare(v, *best) > 0 {
				best = &v
			}
		} else if bestPre == nil || Compare(v, *bestPre) > 0 {
			bestPre = &v
		}
	}
	switch {
	case best != nil:
		return best.String(), true
	case bestPre != nil:
		return bestPre.String(), true
	}
	return "", false
}

// Compatible сообщает, можно ли обновиться с a на b без ломающих изменений:
// мажорные версии совпадают и b >= a. Для v0 semver не даёт гарантий
// совместимости, поэтому дополнительно требуем совпадения минорной версии.
func Compatible(a, b Version) bool {
	if a.Major != b.Major || Compare(b, a) < 0 {
		return false
	}
	if a.Major == 0 {
		return a.Minor == b.Minor
	}
	return true
}

// ModulePath возвращает путь импорта модуля для версии: начиная с v2
// мажорная версия — часть пути (правило импортной совместимости).
func ModulePath(base string, v Version) string {
	if v.Major >= 2 {
		return fmt.Sprintf("%s/v%d", base, v.Major)
	}
	return base
}
