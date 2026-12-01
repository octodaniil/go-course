package options

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	s, err := NewServer("localhost")
	if err != nil || s == nil {
		t.Fatalf("NewServer(localhost) = (%v, %v)", s, err)
	}
	if s.Addr() != "localhost:8080" {
		t.Errorf("Addr() = %q, ожидалось %q", s.Addr(), "localhost:8080")
	}
	if s.Timeout() != 30*time.Second || s.MaxConns() != 100 || s.TLS() {
		t.Errorf("значения по умолчанию: timeout=%v maxConns=%d tls=%v", s.Timeout(), s.MaxConns(), s.TLS())
	}
	if len(s.Tags()) != 0 {
		t.Errorf("Tags() = %v, ожидалось пусто", s.Tags())
	}
	if s.URL() != "http://localhost:8080" {
		t.Errorf("URL() = %q, ожидалось %q", s.URL(), "http://localhost:8080")
	}
}

func TestOptions(t *testing.T) {
	s, err := NewServer("api.example.com",
		WithPort(443),
		WithTLS(),
		WithTimeout(5*time.Second),
		WithMaxConns(1000),
		WithTags("prod", "eu"),
		WithTags("v2"),
	)
	if err != nil || s == nil {
		t.Fatalf("NewServer = (%v, %v)", s, err)
	}
	if s.Addr() != "api.example.com:443" || !s.TLS() || s.Timeout() != 5*time.Second || s.MaxConns() != 1000 {
		t.Errorf("опции не применились: addr=%q tls=%v timeout=%v maxConns=%d", s.Addr(), s.TLS(), s.Timeout(), s.MaxConns())
	}
	if want := []string{"prod", "eu", "v2"}; !reflect.DeepEqual(s.Tags(), want) {
		t.Errorf("Tags() = %v, ожидалось %v", s.Tags(), want)
	}
	if s.URL() != "https://api.example.com:443" {
		t.Errorf("URL() = %q", s.URL())
	}

	// Последняя опция побеждает.
	s, _ = NewServer("h", WithPort(1), WithPort(2))
	if s == nil || s.Addr() != "h:2" {
		t.Errorf("WithPort(1), WithPort(2): ожидался порт 2")
	}
}

func TestTagsCopy(t *testing.T) {
	s, _ := NewServer("h", WithTags("a", "b"))
	if s == nil {
		t.Fatal("NewServer вернул nil")
	}
	tags := s.Tags()
	if len(tags) != 2 {
		t.Fatalf("Tags() = %v, ожидалось [a b]", tags)
	}
	tags[0] = "hacked"
	if s.Tags()[0] != "a" {
		t.Errorf("изменение результата Tags() не должно менять сервер")
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		opts    []Option
		wantSub string
	}{
		{"пустой хост", "", nil, "empty host"},
		{"порт 0", "h", []Option{WithPort(0)}, "new server: invalid port 0"},
		{"порт 70000", "h", []Option{WithPort(70000)}, "new server: invalid port 70000"},
		{"таймаут 0", "h", []Option{WithTimeout(0)}, "new server: invalid timeout 0s"},
		{"отрицательный лимит", "h", []Option{WithTLS(), WithMaxConns(-1)}, "new server: invalid max conns -1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewServer(tt.host, tt.opts...)
			if err == nil {
				t.Fatalf("NewServer: ожидалась ошибка %q", tt.wantSub)
			}
			if s != nil {
				t.Errorf("при ошибке сервер должен быть nil")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("ошибка %q должна содержать %q", err.Error(), tt.wantSub)
			}
		})
	}
}
