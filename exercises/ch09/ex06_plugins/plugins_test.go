package plugins

import (
	"reflect"
	"strings"
	"testing"
)

func TestTransformers(t *testing.T) {
	tests := []struct {
		name     string
		tr       Transformer
		wantName string
		in, out  string
	}{
		{"upper", Upper{}, "upper", "Hello, мир", "HELLO, МИР"},
		{"reverse латиница", Reverse{}, "reverse", "abc", "cba"},
		{"reverse кириллица", Reverse{}, "reverse", "привет", "тевирп"},
		{"reverse пусто", Reverse{}, "reverse", "", ""},
		{"replace", Replace{Old: "кот", New: "пёс"}, "replace", "кот и кот", "пёс и пёс"},
		{"func", Func{N: "trim", F: strings.TrimSpace}, "trim", "  x  ", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tr.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, ожидалось %q", got, tt.wantName)
			}
			if got := tt.tr.Transform(tt.in); got != tt.out {
				t.Errorf("Transform(%q) = %q, ожидалось %q", tt.in, got, tt.out)
			}
		})
	}
}

func TestPipeline(t *testing.T) {
	var zero Pipeline
	if got := zero.Run("как есть"); got != "как есть" {
		t.Errorf("пустой Pipeline.Run = %q, ожидалось %q", got, "как есть")
	}

	p := &Pipeline{}
	ret := p.Use(Func{N: "trim", F: strings.TrimSpace}).Use(Upper{}, Reverse{})
	if ret != p {
		t.Fatalf("Use должен возвращать тот же *Pipeline для сцепления вызовов")
	}
	if got, want := p.Run("  go!  "), "!OG"; got != want {
		t.Errorf("Run = %q, ожидалось %q", got, want)
	}
	if got, want := p.Names(), []string{"trim", "upper", "reverse"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %v, ожидалось %v", got, want)
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry() вернул nil")
	}
	for _, tr := range []Transformer{Upper{}, Reverse{}, Replace{Old: " ", New: "_"}} {
		if err := r.Register(tr); err != nil {
			t.Fatalf("Register(%s): неожиданная ошибка %v", tr.Name(), err)
		}
	}
	if err := r.Register(Upper{}); err == nil {
		t.Errorf("повторная регистрация upper должна вернуть ошибку")
	}
	if err := r.Register(Func{N: "", F: strings.ToLower}); err == nil {
		t.Errorf("регистрация плагина с пустым именем должна вернуть ошибку")
	}

	p, err := r.Build("replace", "upper", "reverse")
	if err != nil {
		t.Fatalf("Build: неожиданная ошибка %v", err)
	}
	if p == nil {
		t.Fatal("Build вернул nil-конвейер без ошибки")
	}
	if got, want := p.Run("hello big world"), "DLROW_GIB_OLLEH"; got != want {
		t.Errorf("Run = %q, ожидалось %q", got, want)
	}

	_, err = r.Build("upper", "rot13")
	if err == nil {
		t.Fatal("Build с неизвестным плагином должен вернуть ошибку")
	}
	if !strings.Contains(err.Error(), "rot13") {
		t.Errorf("ошибка %q должна упоминать имя неизвестного плагина rot13", err)
	}
}
