package semver

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want Version
		ok   bool
	}{
		{"v1.2.3", Version{1, 2, 3, ""}, true},
		{"v0.0.0", Version{0, 0, 0, ""}, true},
		{"v10.20.30", Version{10, 20, 30, ""}, true},
		{"v1.0.0-rc.1", Version{1, 0, 0, "rc.1"}, true},
		{"v2.0.0-beta-2", Version{2, 0, 0, "beta-2"}, true},
		{"1.2.3", Version{}, false},
		{"v1.2", Version{}, false},
		{"v1.2.3.4", Version{}, false},
		{"v01.2.3", Version{}, false},
		{"v1.2.x", Version{}, false},
		{"v1.-2.3", Version{}, false},
		{"v1.2.3-", Version{}, false},
		{"v1.2.3-rc..1", Version{}, false},
		{"v1.2.3-rc_1", Version{}, false},
		{"", Version{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := Parse(tt.in)
			if tt.ok {
				if err != nil || got != tt.want {
					t.Errorf("Parse(%q) = (%+v, %v), ожидалось (%+v, nil)", tt.in, got, err, tt.want)
				}
				if got.String() != tt.in {
					t.Errorf("Parse(%q).String() = %q, ожидалось исходное", tt.in, got.String())
				}
				return
			}
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("Parse(%q): ошибка %v, ожидалось ErrInvalid", tt.in, err)
			}
		})
	}
}

func mustParse(t *testing.T, s string) Version {
	t.Helper()
	v, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return v
}

func TestCompare(t *testing.T) {
	// Каждая версия меньше следующей (порядок из спецификации semver).
	ordered := []string{
		"v0.9.9", "v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta",
		"v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.0.1", "v1.2.0", "v1.10.0", "v2.0.0",
	}
	for i := 0; i+1 < len(ordered); i++ {
		a, b := mustParse(t, ordered[i]), mustParse(t, ordered[i+1])
		if got := Compare(a, b); got != -1 {
			t.Errorf("Compare(%s, %s) = %d, ожидалось -1", ordered[i], ordered[i+1], got)
		}
		if got := Compare(b, a); got != 1 {
			t.Errorf("Compare(%s, %s) = %d, ожидалось 1", ordered[i+1], ordered[i], got)
		}
	}
	for _, s := range ordered {
		if got := Compare(mustParse(t, s), mustParse(t, s)); got != 0 {
			t.Errorf("Compare(%s, %s) = %d, ожидалось 0", s, s, got)
		}
	}
}

func TestLatest(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		want string
		ok   bool
	}{
		{"обычный случай", []string{"v1.2.0", "v1.10.0", "v1.9.3"}, "v1.10.0", true},
		{"стабильная важнее пре-релиза", []string{"v1.0.0", "v2.0.0-rc.1", "v1.5.0"}, "v1.5.0", true},
		{"только пре-релизы", []string{"v2.0.0-alpha", "v2.0.0-beta"}, "v2.0.0-beta", true},
		{"мусор пропускается", []string{"latest", "v1.0", "v0.3.1", "release-5"}, "v0.3.1", true},
		{"ничего нет", []string{"main", "dev"}, "", false},
		{"пусто", nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Latest(tt.tags)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Latest(%v) = (%q, %v), ожидалось (%q, %v)", tt.tags, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCompatible(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"v1.2.3", "v1.9.0", true},
		{"v1.2.3", "v1.2.3", true},
		{"v1.2.3", "v1.2.2", false},
		{"v1.2.3", "v2.0.0", false},
		{"v0.3.0", "v0.3.5", true},
		{"v0.3.0", "v0.4.0", false},
		{"v1.0.0-rc.1", "v1.0.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.a+"->"+tt.b, func(t *testing.T) {
			if got := Compatible(mustParse(t, tt.a), mustParse(t, tt.b)); got != tt.want {
				t.Errorf("Compatible(%s, %s) = %v, ожидалось %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestModulePath(t *testing.T) {
	tests := []struct {
		v    string
		want string
	}{
		{"v0.1.0", "github.com/user/lib"},
		{"v1.9.9", "github.com/user/lib"},
		{"v2.0.0", "github.com/user/lib/v2"},
		{"v13.1.0-rc.1", "github.com/user/lib/v13"},
	}
	for _, tt := range tests {
		t.Run(tt.v, func(t *testing.T) {
			if got := ModulePath("github.com/user/lib", mustParse(t, tt.v)); got != tt.want {
				t.Errorf("ModulePath(%s) = %q, ожидалось %q", tt.v, got, tt.want)
			}
		})
	}
}
