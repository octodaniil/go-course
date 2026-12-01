// Упражнение 11.6 — Семантическое версионирование
//
// Go-модули версионируются по semver: vMAJOR.MINOR.PATCH[-PRERELEASE].
// Реализуй разбор и сравнение версий так, как это делает инструмент go.
//
// Parse(s) (Version, error):
//   - обязателен префикс "v", ровно три числовые части через точку;
//   - числа десятичные, без знака и без ведущих нулей ("01" — ошибка, "0" — можно);
//   - необязательный пре-релиз после первого "-": идентификаторы через точку,
//     каждый непустой и состоит из [0-9A-Za-z-] ("rc.1", "beta-2");
//   - любая ошибка оборачивает ErrInvalid (errors.Is(err, ErrInvalid) == true).
//
// String() — обратно в "v1.2.3" / "v1.2.3-rc.1".
//
// Compare(a, b) — -1, 0, +1. Сначала Major, Minor, Patch как числа. Затем:
//   - версия без пре-релиза СТАРШЕ версии с пре-релизом (v1.0.0-rc.1 < v1.0.0);
//   - идентификаторы пре-релиза сравниваются слева направо: оба числовые — как
//     числа (beta.2 < beta.11), числовой младше буквенного (alpha.1 < alpha.beta),
//     буквенные — лексикографически; если общий префикс равен, короче — младше
//     (alpha < alpha.1).
//
// Latest(tags) — наибольшая версия среди корректных строк (мусор пропускается).
// Стабильные версии важнее пре-релизов: пре-релиз выбирается, только если
// стабильных нет. Нет корректных — ("", false).
//
// Compatible(a, b) — безопасно ли обновиться с a до b: одинаковый Major и b >= a;
// для Major == 0 дополнительно должен совпадать Minor.
//
// ModulePath(base, v) — для Major >= 2 путь модуля получает суффикс "/vN":
// ModulePath("github.com/user/lib", v2.0.0) == "github.com/user/lib/v2".
//
// Подсказка: strings.CutPrefix, strings.Cut, strings.Split, cmp.Compare.
package semver

import "errors"

// ErrInvalid — строка не является корректной версией.
var ErrInvalid = errors.New("invalid semantic version")

// Version — семантическая версия.
type Version struct {
	Major, Minor, Patch int
	Pre                 string // пре-релиз без дефиса: "rc.1"
}

// Parse разбирает версию.
func Parse(s string) (Version, error) {
	// TODO: реализуй
	return Version{}, nil
}

// String возвращает версию в виде строки.
func (v Version) String() string {
	// TODO: реализуй
	return ""
}

// Compare сравнивает версии.
func Compare(a, b Version) int {
	// TODO: реализуй
	return 0
}

// Latest выбирает наибольшую версию.
func Latest(tags []string) (string, bool) {
	// TODO: реализуй
	return "", false
}

// Compatible сообщает, совместимо ли обновление с a до b.
func Compatible(a, b Version) bool {
	// TODO: реализуй
	return false
}

// ModulePath возвращает путь импорта модуля для версии.
func ModulePath(base string, v Version) string {
	// TODO: реализуй
	return ""
}
