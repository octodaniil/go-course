package config

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	d := Default()
	if d.Addr != ":8080" || d.LogLevel != "info" || time.Duration(d.Timeout) != 5*time.Second ||
		d.MaxConns != 100 || d.DB.Pool != 10 || d.DB.DSN != "" {
		t.Errorf("Default() = %+v — значения по умолчанию неверны", d)
	}
}

func TestLoadFull(t *testing.T) {
	in := `{
	  "addr": ":9000",
	  "log_level": "debug",
	  "timeout": "10s",
	  "max_conns": 500,
	  "tags": ["prod", "eu"],
	  "db": {"dsn": "postgres://localhost/app", "pool": 20}
	}`
	cfg, err := Load(strings.NewReader(in))
	if err != nil {
		t.Fatalf("Load: неожиданная ошибка: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load вернул nil без ошибки")
	}
	want := Config{
		Addr: ":9000", LogLevel: "debug", Timeout: Duration(10 * time.Second), MaxConns: 500,
		Tags: []string{"prod", "eu"}, DB: DBConfig{DSN: "postgres://localhost/app", Pool: 20},
	}
	if cfg.Addr != want.Addr || cfg.LogLevel != want.LogLevel || cfg.Timeout != want.Timeout ||
		cfg.MaxConns != want.MaxConns || !slices.Equal(cfg.Tags, want.Tags) || cfg.DB != want.DB {
		t.Errorf("Load = %+v,\nожидалось %+v", *cfg, want)
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(strings.NewReader(`{"db": {"dsn": "sqlite://app.db"}}`))
	if err != nil {
		t.Fatalf("Load: неожиданная ошибка: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load вернул nil без ошибки")
	}
	if cfg.Addr != ":8080" || cfg.LogLevel != "info" || time.Duration(cfg.Timeout) != 5*time.Second ||
		cfg.MaxConns != 100 || cfg.DB.Pool != 10 || cfg.DB.DSN != "sqlite://app.db" {
		t.Errorf("отсутствующие поля должны получить умолчания, получено %+v", *cfg)
	}
}

func TestLoadSyntaxErrors(t *testing.T) {
	tests := map[string]string{
		"битый JSON":          `{"addr": ":1",`,
		"пустой вход":         ``,
		"неизвестное поле":    `{"max_con": 5, "db": {"dsn": "x"}}`,
		"неизвестное в db":    `{"db": {"dsn": "x", "user": "root"}}`,
		"мусор после объекта": `{"db": {"dsn": "x"}} {"addr": ":2"}`,
		"неверный тип":        `{"max_conns": "много", "db": {"dsn": "x"}}`,
		"плохая длительность": `{"timeout": "пять секунд", "db": {"dsn": "x"}}`,
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			cfg, err := Load(strings.NewReader(in))
			if err == nil {
				t.Fatalf("Load(%q) = %+v, ожидалась ошибка", in, cfg)
			}
			if errors.Is(err, ErrInvalid) {
				t.Errorf("ошибка разбора не должна оборачивать ErrInvalid: %v", err)
			}
		})
	}
}

func TestLoadTrailingSpaceOK(t *testing.T) {
	if _, err := Load(strings.NewReader("{\"db\": {\"dsn\": \"x\"}}\n\n  ")); err != nil {
		t.Errorf("пробелы после объекта допустимы, получена ошибка: %v", err)
	}
}

func TestLoadValidation(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		fields []string // имена полей, которые должны упоминаться в ошибке
	}{
		{"нет dsn", `{}`, []string{"db.dsn"}},
		{"пустой addr", `{"addr": "", "db": {"dsn": "x"}}`, []string{"addr"}},
		{"плохой уровень", `{"log_level": "verbose", "db": {"dsn": "x"}}`, []string{"log_level"}},
		{"нулевой timeout", `{"timeout": "0s", "db": {"dsn": "x"}}`, []string{"timeout"}},
		{"большой timeout", `{"timeout": "2m", "db": {"dsn": "x"}}`, []string{"timeout"}},
		{"явный ноль max_conns", `{"max_conns": 0, "db": {"dsn": "x", "pool": 1}}`, []string{"max_conns"}},
		{"pool больше max_conns", `{"max_conns": 5, "db": {"dsn": "x", "pool": 6}}`, []string{"db.pool"}},
		{"всё сразу", `{"addr": "", "log_level": "x", "timeout": "-1s", "max_conns": 20000, "db": {"pool": 0}}`,
			[]string{"addr", "log_level", "timeout", "max_conns", "db.dsn", "db.pool"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(strings.NewReader(tt.in))
			if err == nil {
				t.Fatalf("Load(%s) = %+v, ожидалась ошибка валидации", tt.in, cfg)
			}
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("ошибка валидации должна оборачивать ErrInvalid: %v", err)
			}
			for _, f := range tt.fields {
				if !strings.Contains(err.Error(), f) {
					t.Errorf("ошибка должна упоминать поле %q, получено:\n%v", f, err)
				}
			}
		})
	}
}
