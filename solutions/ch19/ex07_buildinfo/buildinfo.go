// Упражнение 19.7 — Версия из информации о сборке (решение)
package buildinfo

import (
	"runtime/debug"
	"strings"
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
//
// Функция «чистая»: она не вызывает debug.ReadBuildInfo сама, а получает
// результат параметром. Поэтому её легко тестировать — в тестах BuildInfo
// собирается руками, без настоящей сборки в git-репозитории.
func FromBuildInfo(bi *debug.BuildInfo, ldVersion string) Info {
	info := Info{Version: chooseVersion(bi, ldVersion)}
	if bi == nil {
		return info
	}
	info.Module = bi.Main.Path
	info.GoVersion = bi.GoVersion
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			info.Revision = s.Value
			if len(info.Revision) > 12 {
				info.Revision = info.Revision[:12]
			}
		case "vcs.time":
			// Битое значение не повод падать: оставляем нулевое время.
			if t, err := time.Parse(time.RFC3339, s.Value); err == nil {
				info.Time = t
			}
		case "vcs.modified":
			info.Modified = s.Value == "true"
		}
	}
	return info
}

// chooseVersion реализует приоритет: явная версия от CI (через -X) важнее
// версии, вычисленной go build из тега VCS (Go 1.24+), а та важнее "dev".
func chooseVersion(bi *debug.BuildInfo, ldVersion string) string {
	if ldVersion != "" && ldVersion != "dev" {
		return ldVersion
	}
	// "(devel)" — так go build помечает главный модуль, если версию узнать
	// не удалось (go run, -buildvcs=false, сборка вне репозитория, Go < 1.24).
	if bi != nil && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// String форматирует Info в одну строку, опуская пустые части.
func (i Info) String() string {
	var b strings.Builder
	if i.Module != "" {
		b.WriteString(i.Module)
		b.WriteByte(' ')
	}
	b.WriteString(i.Version)

	var extra []string
	if i.Revision != "" {
		extra = append(extra, "rev "+i.Revision)
	}
	if i.Modified {
		extra = append(extra, "dirty")
	}
	if i.GoVersion != "" {
		extra = append(extra, i.GoVersion)
	}
	if len(extra) > 0 {
		b.WriteString(" (")
		b.WriteString(strings.Join(extra, ", "))
		b.WriteByte(')')
	}
	return b.String()
}

// Read читает информацию о сборке текущего бинарника.
func Read(ldVersion string) Info {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		// Бинарник собран без поддержки модулей — данных нет.
		return FromBuildInfo(nil, ldVersion)
	}
	return FromBuildInfo(bi, ldVersion)
}
