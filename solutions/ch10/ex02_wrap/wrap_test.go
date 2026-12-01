package wrap

import (
	"errors"
	"io/fs"
	"strconv"
	"testing"
)

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantIs  error
		wantMsg string
	}{
		{"8080", 8080, nil, "<nil>"},
		{"1", 1, nil, "<nil>"},
		{"65535", 65535, nil, "<nil>"},
		{"0", 0, ErrPortRange, `parse port "0": port out of range`},
		{"65536", 0, ErrPortRange, `parse port "65536": port out of range`},
		{"-1", 0, ErrPortRange, `parse port "-1": port out of range`},
		{"abc", 0, strconv.ErrSyntax, `parse port "abc": strconv.Atoi: parsing "abc": invalid syntax`},
		{"", 0, strconv.ErrSyntax, `parse port "": strconv.Atoi: parsing "": invalid syntax`},
		{"99999999999999999999", 0, strconv.ErrRange, `parse port "99999999999999999999": strconv.Atoi: parsing "99999999999999999999": value out of range`},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParsePort(tt.in)
			if got != tt.want {
				t.Errorf("ParsePort(%q) = %d, ожидалось %d", tt.in, got, tt.want)
			}
			if !errors.Is(err, tt.wantIs) {
				t.Errorf("ParsePort(%q): errors.Is(%v, %v) = false", tt.in, err, tt.wantIs)
			}
			if errText(err) != tt.wantMsg {
				t.Errorf("ParsePort(%q): текст ошибки\n  %q\nожидалось\n  %q", tt.in, errText(err), tt.wantMsg)
			}
		})
	}
}

func TestParsePortNumError(t *testing.T) {
	_, err := ParsePort("x1")
	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("errors.As(%v, *strconv.NumError) = false: исходная ошибка strconv должна быть обёрнута через %%w", err)
	}
	if numErr.Num != "x1" {
		t.Errorf("NumError.Num = %q, ожидалось %q", numErr.Num, "x1")
	}
}

func TestParseAddr(t *testing.T) {
	tests := []struct {
		in       string
		wantHost string
		wantPort int
		wantIs   error
		wantMsg  string
	}{
		{"localhost:8080", "localhost", 8080, nil, "<nil>"},
		{"::1:443", "::1", 443, nil, "<nil>"},
		{"example.com", "", 0, ErrMissingPort, `parse addr "example.com": missing port`},
		{":80", "", 0, ErrEmptyHost, `parse addr ":80": empty host`},
		{"db:99999", "", 0, ErrPortRange, `parse addr "db:99999": parse port "99999": port out of range`},
		{"db:http", "", 0, strconv.ErrSyntax, `parse addr "db:http": parse port "http": strconv.Atoi: parsing "http": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			host, port, err := ParseAddr(tt.in)
			if host != tt.wantHost || port != tt.wantPort {
				t.Errorf("ParseAddr(%q) = (%q, %d), ожидалось (%q, %d)", tt.in, host, port, tt.wantHost, tt.wantPort)
			}
			if !errors.Is(err, tt.wantIs) {
				t.Errorf("ParseAddr(%q): errors.Is(%v, %v) = false", tt.in, err, tt.wantIs)
			}
			if errText(err) != tt.wantMsg {
				t.Errorf("ParseAddr(%q): текст ошибки\n  %q\nожидалось\n  %q", tt.in, errText(err), tt.wantMsg)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	files := map[string]string{
		"dev":  "addr=localhost:3000\n",
		"bad":  "addr=localhost:0",
		"junk": "hello",
	}
	read := func(name string) (string, error) {
		s, ok := files[name]
		if !ok {
			return "", &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		return s, nil
	}

	cfg, err := LoadConfig("dev", read)
	if err != nil || cfg != (Config{Name: "dev", Host: "localhost", Port: 3000}) {
		t.Errorf("LoadConfig(dev) = (%+v, %v)", cfg, err)
	}

	_, err = LoadConfig("prod", read)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadConfig(prod): errors.Is(%v, fs.ErrNotExist) = false", err)
	}
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) || pathErr.Path != "prod" {
		t.Errorf("LoadConfig(prod): ожидалась обёрнутая *fs.PathError с Path=prod, получено %v", err)
	}
	if want := "load config prod: open prod: file does not exist"; errText(err) != want {
		t.Errorf("LoadConfig(prod): текст %q, ожидалось %q", errText(err), want)
	}

	_, err = LoadConfig("bad", read)
	if want := `load config bad: parse addr "localhost:0": parse port "0": port out of range`; errText(err) != want {
		t.Errorf("LoadConfig(bad): текст %q, ожидалось %q", errText(err), want)
	}
	if !errors.Is(err, ErrPortRange) {
		t.Errorf("LoadConfig(bad): errors.Is(err, ErrPortRange) = false")
	}

	_, err = LoadConfig("junk", read)
	if err == nil {
		t.Errorf("LoadConfig(junk): ожидалась ошибка формата")
	}
}
