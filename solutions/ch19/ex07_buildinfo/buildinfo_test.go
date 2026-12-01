package buildinfo

import (
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

// newBI собирает BuildInfo руками — так тест не зависит от того, как и где
// собран тестовый бинарник.
func newBI(path, version string, settings ...string) *debug.BuildInfo {
	bi := &debug.BuildInfo{GoVersion: "go1.23.4"}
	bi.Main.Path = path
	bi.Main.Version = version
	for i := 0; i+1 < len(settings); i += 2 {
		bi.Settings = append(bi.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
	}
	return bi
}

func TestFromBuildInfo(t *testing.T) {
	commitTime := time.Date(2026, 12, 1, 17, 36, 26, 0, time.UTC)
	tests := []struct {
		name      string
		bi        *debug.BuildInfo
		ldVersion string
		want      Info
	}{
		{
			name:      "nil BuildInfo и пустая версия",
			bi:        nil,
			ldVersion: "",
			want:      Info{Version: "dev"},
		},
		{
			name:      "nil BuildInfo, версия из -X",
			bi:        nil,
			ldVersion: "1.2.3",
			want:      Info{Version: "1.2.3"},
		},
		{
			name: "(devel) без VCS",
			bi:   newBI("example.com/app", "(devel)", "-trimpath", "true", "CGO_ENABLED", "0"),
			want: Info{Module: "example.com/app", Version: "dev", GoVersion: "go1.23.4"},
		},
		{
			name: "версия из тега VCS и полные данные VCS",
			bi: newBI("example.com/app", "v1.4.2",
				"vcs", "git",
				"vcs.revision", "99b797d9cae825abc32af51c57684494d7837029",
				"vcs.time", "2026-12-01T17:36:26Z",
				"vcs.modified", "false"),
			want: Info{
				Module: "example.com/app", Version: "v1.4.2", GoVersion: "go1.23.4",
				Revision: "99b797d9cae8", Time: commitTime,
			},
		},
		{
			name:      "-X важнее тега VCS",
			bi:        newBI("example.com/app", "v1.4.2+dirty", "vcs.modified", "true"),
			ldVersion: "2.0.0-rc1",
			want: Info{
				Module: "example.com/app", Version: "2.0.0-rc1", GoVersion: "go1.23.4", Modified: true,
			},
		},
		{
			name:      `"dev" из -X не считается версией`,
			bi:        newBI("example.com/app", "v0.0.0-20261201173626-99b797d9cae8"),
			ldVersion: "dev",
			want: Info{
				Module: "example.com/app", Version: "v0.0.0-20261201173626-99b797d9cae8", GoVersion: "go1.23.4",
			},
		},
		{
			name: "короткий хэш не обрезается, битое время игнорируется",
			bi:   newBI("m", "", "vcs.revision", "abc123", "vcs.time", "вчера", "vcs.modified", "yes"),
			want: Info{Module: "m", Version: "dev", GoVersion: "go1.23.4", Revision: "abc123"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromBuildInfo(tt.bi, tt.ldVersion)
			if got.Module != tt.want.Module || got.Version != tt.want.Version ||
				got.GoVersion != tt.want.GoVersion || got.Revision != tt.want.Revision ||
				got.Modified != tt.want.Modified || !got.Time.Equal(tt.want.Time) {
				t.Errorf("FromBuildInfo(..., %q) = %+v, ожидалось %+v", tt.ldVersion, got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name string
		info Info
		want string
	}{
		{"только версия", Info{Version: "dev"}, "dev"},
		{"модуль и версия", Info{Module: "example.com/app", Version: "v1.4.2"}, "example.com/app v1.4.2"},
		{
			"всё сразу",
			Info{Module: "example.com/app", Version: "v1.4.2", GoVersion: "go1.23.4", Revision: "99b797d9cae8", Modified: true},
			"example.com/app v1.4.2 (rev 99b797d9cae8, dirty, go1.23.4)",
		},
		{"без ревизии", Info{Module: "m", Version: "dev", GoVersion: "go1.23.4"}, "m dev (go1.23.4)"},
		{"грязная без ревизии", Info{Version: "1.0", Modified: true}, "1.0 (dirty)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.info.String(); got != tt.want {
				t.Errorf("Info.String() = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestRead(t *testing.T) {
	// Тестовый бинарник тоже собран с поддержкой модулей, поэтому
	// информация о сборке в нём есть, и версия Go совпадает с рантаймом.
	got := Read("9.9.9")
	if got.Version != "9.9.9" {
		t.Errorf("Read(%q).Version = %q, ожидалось %q", "9.9.9", got.Version, "9.9.9")
	}
	if got.GoVersion != runtime.Version() {
		t.Errorf("Read(...).GoVersion = %q, ожидалось %q (runtime.Version())", got.GoVersion, runtime.Version())
	}
	if got.Module == "" {
		t.Errorf("Read(...).Module пустой, ожидался путь главного модуля")
	}
}
