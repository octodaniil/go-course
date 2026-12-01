// Упражнение 19.7 — Версия из информации о сборке
//
// С Go 1.18 go build встраивает в бинарник информацию о сборке, а
// runtime/debug.ReadBuildInfo() читает её изнутри программы. С Go 1.24
// bi.Main.Version — версия из тега VCS (v1.4.2, псевдоверсия, +dirty);
// если узнать её не удалось (go run, -buildvcs=false, сборка вне
// репозитория) — там "(devel)". Данные VCS лежат в bi.Settings с ключами
// "vcs.revision", "vcs.time" (RFC 3339), "vcs.modified" ("true"/"false").
//
// Часть 1. FromBuildInfo(bi, ldVersion) Info — «чистая» функция:
//   - Version выбирается по приоритету:
//     1) ldVersion (значение, подставленное через -ldflags -X), если оно не
//     пустое и не равно "dev";
//     2) bi.Main.Version, если bi != nil и версия не пустая и не "(devel)";
//     3) иначе "dev".
//   - bi == nil — заполнить только Version.
//   - Module = bi.Main.Path, GoVersion = bi.GoVersion.
//   - Revision — первые 12 символов vcs.revision (короткий хэш не трогать).
//   - Time — разобранный vcs.time; битое значение — оставить нулевое время.
//   - Modified — true, только если vcs.modified == "true".
//
// Часть 2. Info.String() — одна строка, пустые части опускаются:
//
//	Info{Version: "dev"}                                → "dev"
//	Info{Module: "example.com/app", Version: "v1.4.2"}  → "example.com/app v1.4.2"
//	+ Revision "99b797d9cae8", Modified, GoVersion "go1.23.4" →
//	  "example.com/app v1.4.2 (rev 99b797d9cae8, dirty, go1.23.4)"
//	Info{Version: "1.0", Modified: true}                → "1.0 (dirty)"
//
// Часть 3. Read(ldVersion) — прочитать debug.ReadBuildInfo() и передать в
// FromBuildInfo (если ok == false — передать nil).
//
// Подсказка: благодаря тому, что FromBuildInfo получает *debug.BuildInfo
// параметром, её можно тестировать без настоящей сборки в git-репозитории.
package buildinfo

import (
	"runtime/debug"
	"time"
)

// Info — сведения о сборке в удобном для печати виде.
type Info struct {
	Module    string    // путь главного модуля (bi.Main.Path)
	Version   string    // версия: из -X, из тега VCS или "dev"
	GoVersion string    // версия Go, которой собран бинарник
	Revision  string    // первые 12 символов vcs.revision
	Time      time.Time // vcs.time
	Modified  bool      // vcs.modified == "true"
}

// FromBuildInfo превращает *debug.BuildInfo в Info.
func FromBuildInfo(bi *debug.BuildInfo, ldVersion string) Info {
	// TODO: реализуй
	_, _ = bi, ldVersion
	return Info{}
}

// String форматирует Info в одну строку, опуская пустые части.
func (i Info) String() string {
	// TODO: реализуй
	return ""
}

// Read читает информацию о сборке текущего бинарника.
func Read(ldVersion string) Info {
	// TODO: реализуй
	_ = ldVersion
	return Info{}
}
